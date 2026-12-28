//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func openWindow(url string) {
	if exec.Command("open", url).Start() != nil {
		fmt.Println("Open", url)
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "Custom Quest Maker:", msg)
	exec.Command("osascript", "-e", "on run argv", "-e", `display alert "Custom Quest Maker" message (item 1 of argv)`, "-e", "end run", msg).Run()
	os.Exit(1)
}
