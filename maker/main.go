package main

// Custom Quest Maker: makes quests for the Custom Quest tab (the custom_quests plugin of this mod folder).
// Run from <MHGURecomp>/mods/Custom Quest/. -mod <folder> uses another mod folder, -build <spec.json> writes one quest
// without the window (prints its ID and notes), -print-url serves without opening a browser.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	modFlag := flag.String("mod", "", "the Custom Quest mod folder (default: the program's folder)")
	buildFlag := flag.String("build", "", "write the quest described by this JSON file, then exit")
	printURL := flag.Bool("print-url", false, "print the window's address instead of opening it")
	flag.Parse()
	mod := *modFlag
	if mod == "" {
		exe, err := os.Executable()
		if err != nil {
			fatal(err.Error())
		}
		if p, err := filepath.EvalSymlinks(exe); err == nil {
			exe = p
		}
		mod = filepath.Dir(exe)
	}
	mod, _ = filepath.Abs(mod)
	in, err := findInstall(mod)
	if err != nil {
		fatal(err.Error())
	}
	ix := buildIndex(in)
	if len(ix.Quests) == 0 {
		fatal("no quest archive could be read in " + filepath.Join(in.GameDir, "loc", "arc", "quest"))
	}
	names := loadNames(in)
	if len(names.Monster["eng"]) == 0 || len(names.QMsg["eng"]) == 0 {
		fatal("the monster and map names could not be read from " + in.residentLang["eng"])
	}
	cat := buildCatalog(ix, names)
	for em, hp := range loadBaseHP(in) {
		if m := cat.Monsters[em]; m != nil {
			m.BaseHP = hp
		}
	}
	// what was found in the other mods, for the user to read or send
	os.WriteFile(filepath.Join(in.ModDir, "mod_monsters.txt"), []byte(cat.modReport(names)), 0o644)
	mk := &Maker{in: in, ix: ix, names: names, cat: cat}
	if mk.arenaTpl = arenaTemplates(ix); len(mk.arenaTpl) == 0 {
		mk.arenaErr = errNoArena
	}
	mk.gear, mk.gearErr = loadGear(in)
	old, oerr := mk.migrateCampaigns() // (first: the earlier versions' campaigns were in the romfs)
	cerr := mk.syncCampaigns()
	held, herr := mk.holdCampaignLoot() // (campaign quests of an earlier maker: hyperloot.go)
	if len(held) > 0 && cerr == nil {
		cerr = mk.syncCampaigns() // (their Surprise copies, anew)
	}
	back, rerr := mk.restoreLoose()
	moved, merr := mk.migrate()
	freed, kerr := mk.freeKeptSlots()
	fixed, ferr := mk.fixRewards()
	levels, lerr := mk.fixLevels()
	small, serr := mk.fixSmall()
	if len(small) > 0 && serr == nil {
		serr = mk.syncCampaigns() // (their Surprise copies, anew)
	}
	derr := mk.deploy()
	moved = append(moved, freed...)
	for _, e := range []error{oerr, rerr, cerr, herr, kerr, ferr, lerr, serr, derr} {
		if merr == nil {
			merr = e
		}
	}
	if *buildFlag != "" {
		b, err := os.ReadFile(*buildFlag)
		if err != nil {
			fatal(err.Error())
		}
		var s Spec
		if err := json.Unmarshal(b, &s); err != nil {
			fatal(err.Error())
		}
		r, err := mk.save(&s)
		if err != nil {
			fatal(err.Error())
		}
		for _, r := range back {
			fmt.Println("files restored:", r)
		}
		for _, mv := range append(old, moved...) {
			fmt.Println("moved:", mv)
		}
		for _, f := range fixed {
			fmt.Println("reward fixed:", f)
		}
		if len(held) > 0 {
			fmt.Println("Hyper materials taken out of campaign rewards:", held)
		}
		if len(small) > 0 {
			fmt.Println("small monsters taken out:", small)
		}
		fmt.Println(r.id)
		for _, n := range append(r.notes, textWarnings(&s)...) {
			fmt.Println("note:", n)
		}
		return
	}
	app := &App{in: in, ix: ix, names: names, cat: cat, mk: mk, token: newToken(), moved: moved, campMoved: old, fixed: fixed, levels: levels, small: len(small), held: len(held), restored: back}
	if merr != nil {
		app.moveErr = merr.Error()
	}
	err = app.serve(func(url string) {
		if *printURL {
			fmt.Println(url)
			return
		}
		openWindow(url)
	})
	if err != nil {
		fatal(err.Error())
	}
}
