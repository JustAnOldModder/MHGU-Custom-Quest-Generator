package main

// the maker page's campaign requests (campaign.go, campgen.go)

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strconv"
)

type campReq struct {
	Name     string      `json:"name"`
	Slot     int         `json:"slot"`
	Rank     int         `json:"rank"`
	Kind     int         `json:"kind"`
	ID       int         `json:"id"`
	HideKeys bool        `json:"hideKeys"`
	Surprise bool        `json:"surprise"`
	Random   *CampRandom `json:"random"`
	Spec     *Spec       `json:"spec"`
	Data     []byte      `json:"data"`    // an exported campaign (import)
	Replace  bool        `json:"replace"` // in place of the one of its name
}

// every request answers with the campaigns as they are after it (and what the request made)
func (a *App) campRoutes(api func(string, func(http.ResponseWriter, *http.Request))) {
	handle := func(path string, f func(q *campReq, out map[string]any) error) {
		api(path, func(w http.ResponseWriter, r *http.Request) {
			var q campReq
			if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
				a.fail(w, err)
				return
			}
			out := map[string]any{}
			a.mu.Lock()
			defer a.mu.Unlock()
			err := f(&q, out)
			// the campaign played goes into the game as it is now (deploy.go). Not after each of a random campaign's
			// ranks: the page plays it after the last one
			if path != "/api/camp/fill" {
				if derr := a.mk.deploy(); derr != nil {
					out["warning"] = derr.Error()
				}
			}
			if err != nil {
				a.fail(w, err)
				return
			}
			views, err := a.mk.campaignViews()
			if err != nil {
				a.fail(w, err)
				return
			}
			out["campaigns"] = views
			a.writeJSON(w, out)
		})
	}
	handle("/api/camp/new", func(q *campReq, out map[string]any) error {
		if q.Random != nil { // (options that can't work: no campaign)
			if _, err := a.mk.newGenerator(q.Random, nil); err != nil {
				return err
			}
		}
		slot, err := a.mk.newCampaign(q.Name, q.HideKeys, q.Surprise)
		out["slot"] = slot
		return err
	})
	handle("/api/camp/fill", func(q *campReq, out map[string]any) error { // one rank of a random campaign
		if q.Random == nil {
			return errors.New("no random options")
		}
		g, err := a.mk.newGenerator(q.Random, nil)
		if err != nil {
			return err
		}
		return a.mk.randomRank(q.Slot, q.Rank, g)
	})
	handle("/api/camp/play", func(q *campReq, out map[string]any) error { return a.mk.playCampaign(q.Slot) })
	handle("/api/camp/stop", func(q *campReq, out map[string]any) error { return a.mk.stopCampaign() })
	handle("/api/camp/import", func(q *campReq, out map[string]any) error {
		res, err := a.mk.importCampaign(q.Data, q.Replace)
		out["conflict"], out["slot"] = res.Conflict, res.Slot
		return err
	})
	api("/api/camp/export", func(w http.ResponseWriter, r *http.Request) {
		slot, err := strconv.Atoi(r.URL.Query().Get("slot"))
		if err != nil {
			a.fail(w, err)
			return
		}
		a.mu.Lock()
		name, data, err := a.mk.exportCampaign(slot)
		a.mu.Unlock()
		if err != nil {
			a.fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	})
	handle("/api/camp/rename", func(q *campReq, out map[string]any) error { return a.mk.renameCampaign(q.Slot, q.Name) })
	handle("/api/camp/delete", func(q *campReq, out map[string]any) error { return a.mk.deleteCampaign(q.Slot) })
	handle("/api/camp/kind", func(q *campReq, out map[string]any) error { return a.mk.setCampKind(q.Slot, q.ID, q.Kind) })
	handle("/api/camp/remove", func(q *campReq, out map[string]any) error { return a.mk.removeCampQuest(q.Slot, q.ID) })
	handle("/api/camp/options", func(q *campReq, out map[string]any) error {
		return a.mk.setCampOptions(q.Slot, q.HideKeys, q.Surprise, randomInt)
	})
	handle("/api/camp/save", func(q *campReq, out map[string]any) error {
		if q.Spec == nil {
			q.Spec = &Spec{}
		}
		b, err := a.mk.saveCampQuest(q.Slot, q.Rank, q.Kind, q.Spec)
		if err != nil {
			return err
		}
		out["id"], out["notes"] = b.id, append(b.notes, textWarnings(q.Spec)...)
		out["description"], out["reward"] = q.Spec.Description, q.Spec.Reward
		return nil
	})
}
