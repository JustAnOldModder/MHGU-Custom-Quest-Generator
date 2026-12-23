//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func openWindow(url string) {
	if exec.Command("xdg-open", url).Start() != nil {
		fmt.Println("Open", url)
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "Custom Quest Maker:", msg)
	os.Exit(1)
}
