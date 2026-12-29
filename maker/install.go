package main

// Where things are: the maker's exe sits in its mod folder (<MHGURecomp>/mods/Custom Quest/). The game's files are
// <MHGURecomp>/data/nativeNX (MHGURecomp's own layout), DE is the mod folder that has romfs/nativeNX/mhgu_de.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Install struct {
	ModDir   string `json:"modDir"`  // the Custom Quest mod folder (where the exe is)
	Root     string `json:"root"`    // the MHGURecomp folder
	GameDir  string `json:"gameDir"` // the game's nativeNX
	DEDir    string `json:"deDir"`   // DE's nativeNX ("" = DE not found)
	DEName   string `json:"deName"`
	OutDir   string `json:"outDir"`   // where our quests go: <ModDir>/romfs/nativeNX
	StoreDir string `json:"storeDir"` // where campaigns are kept: <ModDir>/campaigns (deploy.go)

	resident     string            // resident.arc
	residentLang map[string]string // lang -> resident_<lang>.arc
}

type settings struct {
	GameDir string   `json:"gameDir,omitempty"`
	DEDir   string   `json:"deDir,omitempty"`
	SaveDir string   `json:"saveDir,omitempty"` // the folder that holds save_0, if not where MHGURecomp keeps it
	Bans    banLists `json:"bans"`              // the random campaign's bans, as last left in the maker
}

// what a random campaign leaves out: monster IDs, map IDs and quest types (campgen.go)
type banLists struct {
	Monsters []int    `json:"monsters"`
	Maps     []int    `json:"maps"`
	Types    []string `json:"types"`
}

func settingsPath(mod string) string { return filepath.Join(mod, "Custom Quest Maker settings.json") }

// parseSettings reads the settings file into v; single backslashes in a Windows path are taken as typed
func parseSettings(b []byte, v any) error {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // (Notepad's byte order mark)
	if err := json.Unmarshal(b, v); err != nil {
		return json.Unmarshal([]byte(strings.ReplaceAll(string(b), `\`, `\\`)), v)
	}
	return nil
}

func loadSettings(mod string) settings {
	var s settings
	if b, err := os.ReadFile(settingsPath(mod)); err == nil {
		parseSettings(b, &s)
	}
	return s
}

// saveBans keeps the bans for the next time, leaving the file's other lines as they are
func saveBans(mod string, bans banLists) error {
	all := map[string]json.RawMessage{}
	b, err := os.ReadFile(settingsPath(mod))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	case len(bytes.TrimSpace(b)) == 0:
	default: // (a file that can't be read is left alone, not overwritten)
		if err := parseSettings(b, &all); err != nil {
			return fmt.Errorf("%s can't be read (%v), so the bans weren't saved", settingsPath(mod), err)
		}
	}
	v, err := json.Marshal(bans)
	if err != nil {
		return err
	}
	all["bans"] = v
	out, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	tmp := settingsPath(mod) + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, settingsPath(mod))
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// a nativeNX folder with the game's quest archives
func gameNativeNX(p string) bool {
	return isFile(filepath.Join(p, "loc", "arc", "quest", "q0010101.arc"))
}

func findInstall(modDir string) (*Install, error) {
	in := &Install{ModDir: modDir, OutDir: filepath.Join(modDir, "romfs", "nativeNX"), StoreDir: filepath.Join(modDir, "campaigns"),
		residentLang: map[string]string{}}
	st := loadSettings(modDir)
	// the MHGURecomp folder: the parent of "mods"
	if strings.EqualFold(filepath.Base(filepath.Dir(modDir)), "mods") {
		in.Root = filepath.Dir(filepath.Dir(modDir))
	} else if isDir(filepath.Join(modDir, "mods")) {
		in.Root = modDir
	} else {
		in.Root = filepath.Dir(filepath.Dir(modDir))
	}
	if st.GameDir != "" && gameNativeNX(st.GameDir) {
		in.GameDir = st.GameDir
	} else {
		for _, c := range []string{
			filepath.Join(in.Root, "data", "nativeNX"), filepath.Join(in.Root, "data", "romfs", "nativeNX"),
			filepath.Join(in.Root, "data"), filepath.Join(in.Root, "romfs", "nativeNX"),
			filepath.Join(in.Root, "game", "nativeNX"), filepath.Join(in.Root, "game", "romfs", "nativeNX"),
		} {
			if gameNativeNX(c) {
				in.GameDir = c
				break
			}
		}
		if in.GameDir == "" { // a deeper look under data/
			filepath.WalkDir(filepath.Join(in.Root, "data"), func(p string, d os.DirEntry, err error) error {
				if err != nil || !d.IsDir() {
					return nil
				}
				if in.GameDir != "" {
					return filepath.SkipAll
				}
				if strings.Count(strings.TrimPrefix(p, in.Root), string(os.PathSeparator)) > 4 {
					return filepath.SkipDir
				}
				if d.Name() == "nativeNX" && gameNativeNX(p) {
					in.GameDir = p
					return filepath.SkipAll
				}
				return nil
			})
		}
	}
	if in.GameDir == "" {
		example := "D:/MHGURecomp/data/nativeNX"
		if runtime.GOOS != "windows" {
			example = "/home/you/MHGURecomp/data/nativeNX"
		}
		return in, fmt.Errorf("the game's files were not found: looked for %s (%s).\n"+
			"Put this folder in %s, or write the game's nativeNX folder in %s,\nfor example {\"gameDir\": \"%s\"}",
			filepath.Join(in.Root, "data", "nativeNX"), filepath.FromSlash("nativeNX/loc/arc/quest"),
			filepath.FromSlash("MHGURecomp/mods/"), settingsPath(modDir), example)
	}
	// DE: the mod whose romfs has nativeNX/mhgu_de
	if st.DEDir != "" && isDir(filepath.Join(st.DEDir, "mhgu_de")) {
		in.DEDir = st.DEDir
	} else {
		mods := filepath.Join(in.Root, "mods")
		ents, _ := os.ReadDir(mods)
		for _, e := range ents {
			if !e.IsDir() {
				continue
			}
			for _, sub := range []string{"romfs", "*/romfs", "*/*/romfs"} {
				ms, _ := filepath.Glob(filepath.Join(mods, e.Name(), sub, "nativeNX", "mhgu_de"))
				if len(ms) > 0 && in.DEDir == "" {
					in.DEDir = filepath.Dir(ms[0])
					in.DEName = e.Name()
				}
			}
		}
	}
	// resident archives (names, map names): their usual places, else a search of the game's folder
	want := map[string]*string{"resident.arc": &in.resident}
	for _, l := range langs {
		s := new(string)
		want["resident_"+l+".arc"] = s
	}
	for name, ptr := range want {
		for _, c := range []string{filepath.Join(in.GameDir, "arc", name), filepath.Join(in.GameDir, strings.TrimSuffix(strings.TrimPrefix(name, "resident_"), ".arc"), "arc", name)} {
			if isFile(c) {
				*ptr = c
				break
			}
		}
	}
	missing := false
	for _, ptr := range want {
		if *ptr == "" {
			missing = true
		}
	}
	if missing {
		filepath.WalkDir(in.GameDir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				if ptr, ok := want[strings.ToLower(d.Name())]; ok && *ptr == "" {
					*ptr = p
				}
			}
			return nil
		})
	}
	for name, ptr := range want {
		if strings.HasPrefix(name, "resident_") && *ptr != "" {
			in.residentLang[strings.TrimSuffix(strings.TrimPrefix(name, "resident_"), ".arc")] = *ptr
		}
	}
	if in.residentLang["eng"] == "" {
		return in, errors.New("the game's resident_eng.arc was not found in " + in.GameDir)
	}
	return in, nil
}
