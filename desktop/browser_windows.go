//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Opens the game in an Edge (or Chrome) app window with its own profile folder.
// With wait=true it returns true once that window has been closed.
func openWindow(url string, wait bool) bool {
	browser := findBrowser()
	if browser == "" {
		// No Edge/Chrome: use the default browser. We cannot see when it closes.
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return false
	}
	profile := filepath.Join(os.Getenv("LOCALAPPDATA"), "FreeSolitaire", "browser")
	os.MkdirAll(profile, 0o755)
	cmd := exec.Command(browser,
		"--app="+url,
		"--user-data-dir="+profile,
		"--window-size=1280,860",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate",
	)
	start := time.Now()
	if err := cmd.Start(); err != nil {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return false
	}
	if !wait {
		return false
	}
	cmd.Wait()
	// If it exited at once, the window was handed to a browser that was already running
	// with this profile; fall back to the heartbeat.
	return time.Since(start) > 8*time.Second
}

func findBrowser() string {
	var dirs []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if d := os.Getenv(env); d != "" {
			dirs = append(dirs, d)
		}
	}
	rel := []string{
		`Microsoft\Edge\Application\msedge.exe`,
		`Google\Chrome\Application\chrome.exe`,
	}
	for _, r := range rel {
		for _, d := range dirs {
			p := filepath.Join(d, r)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

func fatal(msg string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(msg)
	c, _ := syscall.UTF16PtrFromString("フリーソリティア")
	box.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
	os.Exit(1)
}
