package server

import (
	"cmp"
	"net/http"
	"slices"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
	"github.com/dbuchs7/orbithek/internal/item"
)

// townJSON is a town of the album's places (ADR-0293):
// the town the gazetteer names, how many pictures were taken there, and
// the newest of them as its cover.
type townJSON struct {
	gazetteer.Town
	Pictures int            `json:"pictures"`
	Cover    map[string]any `json:"cover"`
}

// albumTowns lists the towns the readable pictures were taken in, narrowed
// as the album is: each with its pictures counted and the newest taken
// as its cover, the towns with the most pictures first. A place its
// uploader keeps to themselves counts for nobody else (ADR-0178);
// pictures with a place far from every town are counted as unnamed.
func (h itemHandlers) albumTowns(w http.ResponseWriter, r *http.Request) {
	f, err := h.albumFilterOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	f.place, f.taken = true, true
	h.read(w, r, func(x *item.Session) (any, error) {
		if err := withCollection(x, &f, r.URL.Query().Get("collection")); err != nil {
			return nil, err
		}
		at := map[string]int{}
		towns := []townJSON{}
		unnamed := 0
		for _, st := range albumStacks(x, f) {
			p := st[0]
			t := townOf(p.Attachment.Photo).In(f.lang)
			if t.Key == "" {
				unnamed++
				continue
			}
			i, ok := at[t.Key]
			if !ok {
				i = len(towns)
				at[t.Key] = i
				video := albumVideo(p.Attachment)
				towns = append(towns, townJSON{Town: t, Cover: map[string]any{
					"item":       map[string]any{"id": p.Item.ID, "key": p.Item.Key},
					"attachment": map[string]any{"id": p.Attachment.ID, "name": p.Attachment.Name, "type": p.Attachment.Type},
					"video":      video, "poster": video && h.d.DB.HasPoster(p.Item.ID, p.Attachment.ID)}})
			}
			towns[i].Pictures++
		}
		slices.SortStableFunc(towns, func(a, b townJSON) int {
			return cmp.Or(cmp.Compare(b.Pictures, a.Pictures), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Key, b.Key))
		})
		return map[string]any{"towns": towns, "unnamed": unnamed, "credit": gazetteer.Attribution, "date": gazetteer.Date()}, nil
	})
}
