//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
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
