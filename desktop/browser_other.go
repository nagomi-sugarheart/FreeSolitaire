//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// Non-Windows builds are for development: print the address and try the default browser.
func openWindow(url string, wait bool) bool {
	fmt.Println("フリーソリティア:", url)
	if os.Getenv("FREESOLITAIRE_NO_BROWSER") == "" {
		exec.Command("xdg-open", url).Start()
	}
	return false
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
