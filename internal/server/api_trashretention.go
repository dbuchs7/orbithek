package server

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/site"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// trashRetentionRoutes set how long the trash keeps what is put in it and
// remove what is overdue (ADR-draft-the-trash-keeps-items-for-a-time).
func trashRetentionRoutes(h itemHandlers) []Route {
	a := authHandlers{d: h.d}
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/trash/retention", Summary: "How long the trash keeps items: automatic (overdue items are removed for good every day), days; with the bounds of days", Handler: http.HandlerFunc(h.trashRetention), Response: trashRetentionAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/trash/retention", Summary: "Set how long the trash keeps items: automatic, days (administrators)", Handler: http.HandlerFunc(a.setTrashRetention), Request: site.TrashRetention{}, Response: trashRetentionAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/trash/retention/preview", Summary: "How many entries of the trash, in every space, a period of days would remove now, and how many it holds; changes nothing (administrators)", Handler: http.HandlerFunc(a.previewTrashRetention), Response: trashPreview{}},
		{Method: http.MethodPost, Pattern: "/api/trash/retention/run", Summary: "Remove for good now what has lain in the trash longer than the period set (administrators)", Handler: http.HandlerFunc(a.runTrashRetention), Response: trashEmptied{}},
	}
}

type (
	// trashRetentionAnswer is the period set and the bounds a period
	// keeps to.
	trashRetentionAnswer struct {
		Settings site.TrashRetention `json:"settings"`
		MinDays  int                 `json:"minDays"`
		MaxDays  int                 `json:"maxDays"`
	}
	// trashPreview counts what a period would remove.
	trashPreview struct {
		Days    int `json:"days"`
		Overdue int `json:"overdue"`
		Entries int `json:"entries"`
	}
	// trashEmptied counts what a run removed.
	trashEmptied struct {
		Entries int `json:"entries"`
		Items   int `json:"items"`
	}
)

func (h itemHandlers) trashRetention(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, trashRetentionAnswer{Settings: h.d.DB.Site.TrashRetention(), MinDays: site.MinTrashDays, MaxDays: site.MaxTrashDays})
}

func (h authHandlers) setTrashRetention(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.adminOnly(w, r)
	if !ok {
		return
	}
	var req site.TrashRetention
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	switch err := h.d.DB.Site.SetTrashRetention(actor, req); {
	case errors.Is(err, site.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "setting not saved")
		return
	}
	h.record(audit.Entry{Event: audit.TrashRetentionChanged, Actor: actor, Addr: clientAddr(r), Detail: map[string]string{
		"automatic": strconv.FormatBool(req.Automatic), "days": strconv.Itoa(req.Days),
	}})
	writeJSON(w, http.StatusOK, trashRetentionAnswer{Settings: h.d.DB.Site.TrashRetention(), MinDays: site.MinTrashDays, MaxDays: site.MaxTrashDays})
}

// trashDeadline is the time before which what was trashed is overdue
// under a period of days.
func trashDeadline(now time.Time, days int) time.Time { return now.AddDate(0, 0, -days) }

func (h authHandlers) previewTrashRetention(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.adminOnly(w, r); !ok {
		return
	}
	days := h.d.DB.Site.TrashRetention().Days
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < site.MinTrashDays || n > site.MaxTrashDays {
			writeError(w, http.StatusBadRequest, "days is "+strconv.Itoa(site.MinTrashDays)+" to "+strconv.Itoa(site.MaxTrashDays))
			return
		}
		days = n
	}
	out := trashPreview{Days: days}
	now := time.Now()
	h.d.DB.Read(func(s *item.Store) {
		out.Entries = len(s.Overdue(now))
		if days > 0 {
			out.Overdue = len(s.Overdue(trashDeadline(now, days)))
		}
	})
	writeJSON(w, http.StatusOK, out)
}

func (h authHandlers) runTrashRetention(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.adminOnly(w, r)
	if !ok {
		return
	}
	if h.d.DB.Site.TrashRetention().Days == 0 {
		writeError(w, http.StatusConflict, "set a period first")
		return
	}
	entries, items, err := EmptyTrash(h.d.DB, actor, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "emptying the trash stopped: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, trashEmptied{Entries: entries, Items: items})
}

// trashBatch bounds how many entries of the trash one run removes, so a
// trash filled over years does not hold the store's lock for long; the
// next day's run goes on.
const trashBatch = 500

// EmptyTrash removes for good what has lain in the trash of any space
// longer than the period set, with what was trashed with it, and records
// in the audit trail what it did, started by actor
// (ADR-draft-the-trash-keeps-items-for-a-time). The server runs it every
// day while the period is automatic. Without a period it removes nothing.
func EmptyTrash(db *storage.DB, actor string, now time.Time) (entries, items int, err error) {
	days := db.Site.TrashRetention().Days
	if days < site.MinTrashDays {
		return 0, 0, nil
	}
	err = db.Write(func(s *item.Store) error {
		var err error
		entries, items, err = s.EmptyTrash(trashDeadline(now, days), trashBatch)
		return err
	})
	if entries > 0 || err != nil {
		detail := map[string]string{"entries": strconv.Itoa(entries), "items": strconv.Itoa(items), "days": strconv.Itoa(days)}
		if err != nil {
			detail["error"] = err.Error()
		}
		db.Audit.Record(audit.Entry{Event: audit.TrashEmptied, Actor: actor, Detail: detail})
	}
	return entries, items, err
}
