//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// the default browser; without xdg-open the address is printed instead
func openWindow(url string) {
	if exec.Command("xdg-open", url).Start() != nil {
		fmt.Println("Open", url)
	}
}

// started by a double click there is no terminal to read: a dialog too, where the desktop has a tool for one
func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "Custom Quest Maker:", msg)
	for _, c := range [][]string{
		{"zenity", "--error", "--no-markup", "--title=Custom Quest Maker", "--text=" + msg},
		{"kdialog", "--title", "Custom Quest Maker", "--error", msg},
	} {
		if _, err := exec.LookPath(c[0]); err == nil {
			exec.Command(c[0], c[1:]...).Run()
			break
		}
	}
	os.Exit(1)
}

// whether MHGURecomp is running (it keeps the save in memory and writes it back)
func gameRunning() bool {
	comms, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, c := range comms {
		if b, err := os.ReadFile(c); err == nil && strings.TrimSpace(string(b)) == "mhgurecomp" {
			return true
		}
	}
	return false
}
