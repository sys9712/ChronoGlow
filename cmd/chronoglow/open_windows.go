//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func findWindowsChromium() string {
	for _, bin := range []string{"msedge", "chrome", "brave"} {
		if p, err := exec.LookPath(bin); err == nil {
			return p
		}
	}

	pf86 := os.Getenv("ProgramFiles(x86)")
	pf := os.Getenv("ProgramFiles")
	localAppData := os.Getenv("LOCALAPPDATA")

	candidates := []string{
		filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(localAppData, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pf, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
	}
	for _, p := range candidates {
		if p != "" {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	return ""
}

// openApp launches ChronoGlow as a standalone frameless app window on Windows without any CMD console.
// Returns true if it waited for the standalone window to close.
func openApp(url string, forceBrowser bool) bool {
	if !forceBrowser {
		if browserPath := findWindowsChromium(); browserPath != "" {
			profileDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "ChronoGlow", "AppProfile")
			_ = os.MkdirAll(profileDir, 0o755)

			cmd := exec.Command(
				browserPath,
				"--app="+url,
				"--user-data-dir="+profileDir,
				"--window-size=1120,780",
				"--no-first-run",
				"--no-default-browser-check",
			)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			if err := cmd.Start(); err == nil {
				_ = cmd.Wait()
				return true
			}
		}
	}

	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
	return false
}
