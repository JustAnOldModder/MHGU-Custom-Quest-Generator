package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// restoreLoose writes back each quest's missing loose files (questData, questLink, texts) from its archive. The game
// loads them for every installed quest before it lets the hunter in, and waits for ever on a missing one. Files that
// are there are left alone.
func (m *Maker) restoreLoose() (restored []string, err error) {
	var errs []string
	for _, id := range sortedKeys(m.ix.Mine) {
		n, e := m.restoreQuest(id)
		if e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
		}
		if n > 0 {
			restored = append(restored, fmt.Sprintf("%d (%d files)", id, n))
		}
	}
	if len(errs) > 0 {
		err = fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return restored, err
}

func (m *Maker) restoreQuest(id int) (n int, err error) {
	b, err := os.ReadFile(m.questPath(id))
	if err != nil {
		return 0, err
	}
	ents, err := readArc(b)
	if err != nil {
		return 0, err
	}
	sid := fmt.Sprintf("%07d", id)
	for _, e := range ents {
		var rel string
		switch e.Type {
		case typeQD:
			rel = filepath.Join("loc", "quest", "questData", "questData_"+sid+".ext")
		case typeLink:
			rel = filepath.Join("loc", "quest", "questLink", "questLink_"+sid+".qdl")
		case typeGMD:
			lang := e.Path[strings.LastIndex(e.Path, "_")+1:]
			rel = filepath.Join(lang, "quest", "questData", "questData_"+sid+"_"+lang+".gmd")
		default:
			continue
		}
		p := filepath.Join(m.in.OutDir, rel)
		if isFile(p) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return n, err
		}
		if err := os.WriteFile(p, e.Data, 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
