//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openApp(url string, forceBrowser bool) bool {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("open", url).Start()
		return false
	}

	if !forceBrowser {
		candidates := []string{
			"google-chrome",
			"chromium",
			"chromium-browser",
			"microsoft-edge",
			"brave-browser",
		}
		for _, bin := range candidates {
			if path, err := exec.LookPath(bin); err == nil {
				if err := exec.Command(path, "--app="+url).Start(); err == nil {
					return false
				}
			}
		}
	}

	if path, err := exec.LookPath("xdg-open"); err == nil {
		_ = exec.Command(path, url).Start()
	}
	return false
}
