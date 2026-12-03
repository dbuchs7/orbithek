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
// remove what is overdue (ADR-0270).
func trashRetentionRoutes(h itemHandlers) []Route {
	a := authHandlers{d: h.d}
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/trash/retention", Summary: "How long the trash keeps items: automatic (overdue items are removed for good every day), days; with the bounds of days", Handler: http.HandlerFunc(h.trashRetention), Response: trashRetentionAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/trash/retention", Summary: "Set how long the trash keeps items: automatic, days (administrators)", Handler: http.HandlerFunc(a.setTrashRetention), Request: site.TrashRetention{}, Response: trashRetentionAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/trash/retention/preview", Summary: "How many entries of the trash, in every space, a period of days would remove now, and how many it holds; changes nothing (administrators)", Handler: http.HandlerFunc(a.previewTrashRetention), Response: trashPreview{}},
		{Method: http.MethodPost, Pattern: "/api/trash/retention/run", Summary: "Remove for good now what has lain in the trash longer than the period set (administrators)", Handler: http.HandlerFunc(a.runTrashRetention), Response: trashEmptied{}},
		{Method: http.MethodGet, Pattern: "/api/spaces/{space}/trash/retention", Summary: "How long the trash of a space keeps items: mode (site, days or keep) and days as set for the space, the days in effect (0: nothing is removed by itself), from how many days before its removal an entry is marked (warnDays), how many readable entries are due within them (dueSoon), and whether the caller may set it", Handler: http.HandlerFunc(h.spaceTrashRetention), Response: spaceTrashAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/spaces/{space}/trash/retention", Summary: "Set how long the trash of a space keeps items: mode site (as the site does), days (with days) or keep (space administrators)", Handler: http.HandlerFunc(h.setSpaceTrashRetention), Request: spaceTrashRequest{}, Response: spaceTrashAnswer{}},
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
	// spaceTrashRequest sets how the trash of a space keeps items.
	spaceTrashRequest struct {
		Mode string `json:"mode"`
		Days int    `json:"days,omitempty"`
	}
	// spaceTrashAnswer is how the trash of a space keeps items.
	spaceTrashAnswer struct {
		Mode      string          `json:"mode"`
		Days      int             `json:"days,omitempty"`
		Effective int             `json:"effective"`
		WarnDays  int             `json:"warnDays"`
		DueSoon   int             `json:"dueSoon"`
		MinDays   int             `json:"minDays"`
		MaxDays   int             `json:"maxDays"`
		May       map[string]bool `json:"may"`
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

// trashUntil is when an entry trashed at a time leaves the trash for good
// under a period of days, and whether now lies in the days of warning
// before that.
func trashUntil(at time.Time, days int, now time.Time) (until time.Time, soon bool) {
	until = at.AddDate(0, 0, days)
	return until, !now.Before(until.AddDate(0, 0, -site.TrashWarnDays(days)))
}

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
	// Rooms with a period of their own keep to it, whatever the site's.
	as := site.TrashRetention{Automatic: true, Days: days}
	h.d.DB.Read(func(s *item.Store) {
		out.Entries = len(s.Overdue(now))
		out.Overdue = len(s.OverdueBy(func(space string) (time.Time, bool) {
			d := h.d.DB.Site.TrashDaysWith(as, space)
			return trashDeadline(now, d), d > 0
		}))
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
	entries, items, err := EmptyTrash(h.d.DB, actor, time.Now(), true)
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

// EmptyTrash removes for good what has lain in the trash of a space longer
// than the period in effect there, with what was trashed with it, and
// records in the audit trail what it did, started by actor (ADR-0270). A
// space's own period wins over the site's
// (ADR-0276). The server runs it every
// day; the site's period then counts while it is automatic, and with
// asked, a run an administrator starts, whenever one is set.
func EmptyTrash(db *storage.DB, actor string, now time.Time, asked bool) (entries, items int, err error) {
	before := func(space string) (time.Time, bool) {
		d := db.Site.TrashDays(space, asked)
		return trashDeadline(now, d), d > 0
	}
	err = db.Write(func(s *item.Store) error {
		var err error
		entries, items, err = s.EmptyTrash(before, trashBatch)
		return err
	})
	if entries > 0 || err != nil {
		detail := map[string]string{"entries": strconv.Itoa(entries), "items": strconv.Itoa(items), "days": strconv.Itoa(db.Site.TrashRetention().Days)}
		if err != nil {
			detail["error"] = err.Error()
		}
		db.Audit.Record(audit.Entry{Event: audit.TrashEmptied, Actor: actor, Detail: detail})
	}
	return entries, items, err
}

// spaceTrashOf answers how the trash of a space keeps items, for one who
// reads the space; ok is false when there is no such space for them (D10).
func (h itemHandlers) spaceTrashOf(r *http.Request, key string) (out spaceTrashAnswer, ok bool) {
	st := h.d.DB.Site.SpaceTrash(key)
	days := h.d.DB.Site.TrashDays(key, false)
	out = spaceTrashAnswer{Mode: st.Mode, Days: st.Days, Effective: days, WarnDays: site.TrashWarnDays(days),
		MinDays: site.MinTrashDays, MaxDays: site.MaxTrashDays, May: map[string]bool{"set": h.spaceRole(r, key) >= item.SpaceAdmin}}
	now := time.Now()
	h.d.DB.Read(func(s *item.Store) {
		entries, err := s.As(who(r)).TrashOf(key)
		if err != nil {
			return
		}
		ok = true
		if days == 0 {
			return
		}
		for _, e := range entries {
			if _, soon := trashUntil(e.At, days, now); soon {
				out.DueSoon++
			}
		}
	})
	return out, ok
}

func (h itemHandlers) spaceTrashRetention(w http.ResponseWriter, r *http.Request) {
	out, ok := h.spaceTrashOf(r, r.PathValue("space"))
	if !ok {
		writeError(w, http.StatusNotFound, "no such space")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h itemHandlers) setSpaceTrashRetention(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("space")
	if _, ok := h.spaceTrashOf(r, key); !ok {
		writeError(w, http.StatusNotFound, "no such space")
		return
	}
	if h.spaceRole(r, key) < item.SpaceAdmin {
		writeError(w, http.StatusForbidden, "space administrators only")
		return
	}
	var req spaceTrashRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	switch err := h.d.DB.Site.SetSpaceTrash(who(r), site.SpaceTrash{Space: key, Mode: req.Mode, Days: req.Days}); {
	case errors.Is(err, site.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "setting not saved")
		return
	}
	h.d.DB.Audit.Record(audit.Entry{Event: audit.TrashRetentionChanged, Actor: who(r), Addr: clientAddr(r), Detail: map[string]string{
		"space": key, "mode": req.Mode, "days": strconv.Itoa(req.Days),
	}})
	out, _ := h.spaceTrashOf(r, key)
	writeJSON(w, http.StatusOK, out)
}
