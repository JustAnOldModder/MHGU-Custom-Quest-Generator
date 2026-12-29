package main

// The maker's window: a page served on 127.0.0.1 (a random port), opened in Edge's app mode. Every call carries the
// session's token; the program ends when the page stops calling (the window closed).

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var uiHTML string

const version = "1.8"

type App struct {
	in        *Install
	ix        *Index
	names     *Names
	cat       *Catalog
	mk        *Maker
	token     string
	mu        sync.Mutex // one change at a time
	moved     []string   // quests moved to their event IDs at start
	campMoved []string   // an earlier version's campaigns taken into the campaigns folder
	held      int        // campaign quests whose later Hyper materials were taken out at start (hyperloot.go)
	restored  []string   // quests whose missing loose files were written back at start
	moveErr   string
	fixed     []string  // quests whose reward was rounded at start (one faint too many otherwise)
	levels    []int     // quests whose carve ranks were set right at start (levels.go)
	small     int       // quests whose small monsters were taken out at start (nosmall.go)
	conns     int       // open event streams (the page holds one while it is open)
	ever      bool      // a page has connected
	zero      time.Time // when the last stream closed
	smu       sync.Mutex
}

type QuestItem struct {
	ID        int    `json:"id"`
	Star      int    `json:"star"`
	Title     string `json:"title"`
	Objective string `json:"objective"`
	Monsters  []int  `json:"monsters"`
	Stage     int    `json:"stage"`
	Arena     bool   `json:"arena"`
}

func (a *App) mine() []QuestItem {
	out := []QuestItem{}
	for _, id := range sortedKeys(a.ix.Mine) {
		r := a.ix.Mine[id]
		it := QuestItem{ID: id, Star: a.mk.shownStar(id, r.QD), Objective: objectiveOf(r.QD), Stage: r.QD.Stage(), Arena: arenaID(id)}
		for _, b := range r.QD.Bosses() {
			it.Monsters = append(it.Monsters, b.Em)
		}
		if t, _, err := questTexts(r.File, id); err == nil && t["eng"] != nil {
			it.Title = t["eng"][0]
		}
		out = append(out, it)
	}
	return out
}

func spawnSplits() [][]int {
	return [][]int{{1, 1, 1, 1, 1}, {1, 1, 1, 2, 0}, {1, 1, 2, 1, 0}, {1, 2, 1, 1, 0}, {1, 2, 2, 0, 0}, {2, 1, 1, 1, 0},
		{2, 1, 2, 0, 0}, {2, 2, 1, 0, 0}, {2, 2, 2, 2, 2}}
}

func (a *App) init() map[string]any {
	mons := []*MonInfo{}
	for _, em := range sortedKeys(a.cat.Monsters) {
		mons = append(mons, a.cat.Monsters[em])
	}
	sort.SliceStable(mons, func(i, j int) bool { return strings.ToLower(mons[i].Name) < strings.ToLower(mons[j].Name) })
	req := []map[string]any{} // the game's requirements (maker.go reqTable), its own names, by kind
	groups := map[int]string{0: "", 1: "Hunter Rank", 3: "Weapon", 4: "Hunting Style", 2: "Gear and items",
		7: "Gear and items", 5: "Players", 6: "Players"}
	order := map[string]int{"": 0, "Hunter Rank": 1, "Weapon": 2, "Hunting Style": 3, "Gear and items": 4, "Players": 5}
	for r := range reqTable {
		n := a.names.requirement(r, "eng")
		if n == "" || !reqOffered(r) {
			continue
		}
		req = append(req, map[string]any{"value": r, "name": n, "group": groups[reqTable[r].kind]})
	}
	sort.SliceStable(req, func(i, j int) bool { return order[req[i]["group"].(string)] < order[req[j]["group"].(string)] })
	nando := [][2]float32{}
	for _, row := range a.names.Nando {
		nando = append(nando, [2]float32{row[0], row[1]})
	}
	de := ""
	if a.in.DEDir != "" {
		de = a.in.DEName
		if de == "" {
			de = a.in.DEDir
		}
	}
	arenaErr, gearErr := "", ""
	if a.mk.arenaErr != nil {
		arenaErr = a.mk.arenaErr.Error()
	}
	if a.mk.gearErr != nil {
		gearErr = "The loadout editor needs the game's gear tables: " + a.mk.gearErr.Error()
	}
	camps, err := a.mk.campaignViews()
	campErr := ""
	if err != nil {
		campErr = "The campaigns could not be read: " + err.Error()
	}
	return map[string]any{"monsters": mons, "stages": a.cat.Stages, "requirements": req, "quests": a.mine(),
		"campaigns": camps, "campaignError": campErr, "bans": loadSettings(a.in.ModDir).Bans,
		"spawn": spawnSplits(), "nando": nando, "game": a.in.GameDir, "de": de, "out": a.in.OutDir, "store": a.in.StoreDir,
		"gameQuests": len(a.ix.Quests), "version": version, "moved": a.moved, "campMoved": a.campMoved, "restored": a.restored, "moveError": a.moveErr,
		"fixed": a.fixed, "levels": a.levels, "small": a.small, "held": a.held, "arenaStages": a.mk.arenaStages(), "arenaError": arenaErr, "gearError": gearErr}
}

func (a *App) writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func (a *App) fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (a *App) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.URL.Query().Get("t") != a.token {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data:")
		fmt.Fprint(w, strings.Replace(uiHTML, "__TOKEN__", a.token, 1))
	})
	api := func(path string, f func(w http.ResponseWriter, r *http.Request)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Token") != a.token && r.URL.Query().Get("t") != a.token {
				http.Error(w, "forbidden", 403)
				return
			}
			f(w, r)
		})
	}
	api("/api/init", func(w http.ResponseWriter, r *http.Request) { a.writeJSON(w, a.init()) })
	api("/api/bans", func(w http.ResponseWriter, r *http.Request) { // the random campaign's bans, kept for next time
		var bans banLists
		if err := json.NewDecoder(r.Body).Decode(&bans); err != nil {
			a.fail(w, err)
			return
		}
		a.mu.Lock()
		err := saveBans(a.in.ModDir, bans)
		a.mu.Unlock()
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeJSON(w, bans)
	})
	api("/api/gear", func(w http.ResponseWriter, r *http.Request) {
		if a.mk.gear == nil {
			a.fail(w, a.mk.gearErr)
			return
		}
		a.writeJSON(w, a.mk.gear)
	})
	api("/api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		a.smu.Lock()
		a.conns++
		a.ever = true
		a.smu.Unlock()
		defer func() {
			a.smu.Lock()
			a.conns--
			if a.conns == 0 {
				a.zero = time.Now()
			}
			a.smu.Unlock()
		}()
		fmt.Fprint(w, "event: hello\ndata: 1\n\n")
		fl.Flush()
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-t.C:
				fmt.Fprint(w, ": keep-alive\n\n")
				fl.Flush()
			}
		}
	})
	api("/api/auto", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Star      int    `json:"star"`
			Objective string `json:"objective"`
			Monsters  []int  `json:"monsters"`
			Carts     int    `json:"carts"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			a.fail(w, err)
			return
		}
		a.writeJSON(w, a.cat.auto(req.Star, req.Objective, req.Monsters, req.Carts))
	})
	api("/api/supply", func(w http.ResponseWriter, r *http.Request) { // the usual supply box of the quest as set
		var s Spec
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			a.fail(w, err)
			return
		}
		s.Supply = nil
		if s.Title == "" {
			s.Title = "-"
		}
		a.mu.Lock()
		b, err := a.mk.build(&s)
		a.mu.Unlock()
		if err != nil {
			a.fail(w, err)
			return
		}
		g := groupsOf(b.supp)
		if s.Sub == nil || s.Objective == "huntathon" {
			g = shownGroups(g)
		}
		if s.Objective != "huntathon" { // (delivery 2 is the Paw Pass Ticket's)
			g = slices.DeleteFunc(g, func(x SupplyGroup) bool { return x.Label == 2 })
		}
		a.writeJSON(w, g)
	})
	api("/api/subquests", func(w http.ResponseWriter, r *http.Request) {
		var s Spec
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			a.fail(w, err)
			return
		}
		a.mu.Lock()
		o := a.mk.subOptions(&s)
		a.mu.Unlock()
		a.writeJSON(w, o)
	})
	api("/api/quest", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		s, err := a.mk.load(id)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeJSON(w, s)
	})
	api("/api/rewards", func(w http.ResponseWriter, r *http.Request) {
		em, _ := strconv.Atoi(r.URL.Query().Get("em"))
		a.writeJSON(w, a.rewardChoices(em))
	})
	api("/api/save", func(w http.ResponseWriter, r *http.Request) {
		var s Spec
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			a.fail(w, err)
			return
		}
		a.mu.Lock()
		b, err := a.mk.save(&s)
		var mine []QuestItem
		if err == nil {
			mine = a.mine()
		}
		a.mu.Unlock()
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeJSON(w, map[string]any{"id": b.id, "notes": append(b.notes, textWarnings(&s)...), "quests": mine,
			"description": s.Description, "reward": s.Reward})
	})
	api("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			a.fail(w, err)
			return
		}
		a.mu.Lock()
		err := a.mk.delete(req.ID)
		out := map[string]any{}
		if err == nil {
			if e := a.mk.deploy(); e != nil { // (a place freed can be the campaign's)
				out["warning"] = e.Error()
			}
		}
		out["quests"] = a.mine()
		a.mu.Unlock()
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeJSON(w, out)
	})
	a.campRoutes(api)
	a.restrictedRoutes(api)
	return mux
}

type RewardChoice struct {
	ID    int    `json:"id"`
	Star  int    `json:"star"`
	Title string `json:"title"`
	Src   string `json:"src"`
}

// the quests whose rewards a quest of this monster can give: the game's (and DE's) quests with it as the target
func (a *App) rewardChoices(em int) []RewardChoice {
	out := []RewardChoice{}
	seen := map[int]bool{}
	for _, rk := range []int{1, 3, 5} {
		for _, s := range a.cat.rewards[[2]int{em, rk}] {
			q := s.rec.QD
			if seen[q.ID()] || s.rec.Link[8] == "" || s.rec.Link[8] == "rem_000000" {
				continue
			}
			seen[q.ID()] = true
			c := RewardChoice{ID: q.ID(), Star: q.Star(), Src: s.rec.Src}
			if t, _, err := questTexts(s.rec.File, q.ID()); err == nil && t["eng"] != nil {
				c.Title = strings.ReplaceAll(t["eng"][0], "\r\n", " ")
			}
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Star != out[j].Star {
			return out[i].Star < out[j].Star
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// serve until the page is gone: its event stream closed (the window closed) and no page came back within 5 s
func (a *App) serve(opened func(url string)) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/?t=%s", ln.Addr().(*net.TCPAddr).Port, a.token)
	srv := &http.Server{Handler: a.handler(), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	start := time.Now()
	opened(url)
	for {
		time.Sleep(time.Second)
		a.smu.Lock()
		conns, ever, zero := a.conns, a.ever, a.zero
		a.smu.Unlock()
		switch {
		case !ever && time.Since(start) > 3*time.Minute:
			return fmt.Errorf("the window did not open: open %s in a browser", url)
		case ever && conns == 0 && time.Since(zero) > 5*time.Second:
			return nil
		}
	}
}
