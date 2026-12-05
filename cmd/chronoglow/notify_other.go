//go:build !windows

package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func initNotifier()    {}
func cleanupNotifier() {}

func sendNativeNotification(title, body string) {
	switch runtime.GOOS {
	case "darwin":
		esc := func(s string) string {
			s = strings.ReplaceAll(s, `\`, `\\`)
			return strings.ReplaceAll(s, `"`, `\"`)
		}
		script := fmt.Sprintf(`display notification "%s" with title "%s"`, esc(body), esc(title))
		_ = exec.Command("osascript", "-e", script).Start()
	default:
		if path, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command(path, title, body).Start()
		}
	}
}
