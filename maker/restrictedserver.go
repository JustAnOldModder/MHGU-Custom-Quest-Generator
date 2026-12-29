package main

// the maker page's Restricted Mode requests (restricted.go)

import (
	"encoding/json"
	"net/http"
)

func (a *App) restrictedRoutes(api func(string, func(http.ResponseWriter, *http.Request))) {
	handle := func(path string, f func(q *RestrictedReq, out map[string]any) error) {
		api(path, func(w http.ResponseWriter, r *http.Request) {
			var q RestrictedReq
			if r.Method == http.MethodPost {
				if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
					a.fail(w, err)
					return
				}
			}
			out := map[string]any{}
			a.mu.Lock()
			defer a.mu.Unlock()
			if err := f(&q, out); err != nil {
				a.fail(w, err)
				return
			}
			out["restricted"] = a.mk.in.restrictedInfo()
			a.writeJSON(w, out)
		})
	}
	handle("/api/restricted/info", func(q *RestrictedReq, out map[string]any) error { return nil })
	handle("/api/restricted/check", func(q *RestrictedReq, out map[string]any) error {
		_, err := a.mk.in.checkRestricted(q)
		return err
	})
	handle("/api/restricted/create", func(q *RestrictedReq, out map[string]any) error {
		backup, err := a.mk.in.createRestricted(q)
		out["backup"], out["name"] = backup, q.Name
		return err
	})
	handle("/api/restricted/remove", func(q *RestrictedReq, out map[string]any) error {
		return a.mk.in.setRestricted(q.Name, false)
	})
}
