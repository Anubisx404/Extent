package frontend

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func FindBrowser() (string, error) {
	for _, envKey := range []string{"EXTENT_BROWSER_BIN", "CHROME_BIN"} {
		if p := strings.TrimSpace(os.Getenv(envKey)); p != "" {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}

	var globs []string
	if runtime.GOOS == "windows" {
		if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
			globs = append(globs,
				filepath.Join(localApp, "ms-playwright", "chromium-*", "chrome-win64", "chrome.exe"),
				filepath.Join(localApp, "ms-playwright", "chromium_headless_shell-*", "chrome-headless-shell-win64", "chrome-headless-shell.exe"),
			)
		}
		globs = append(globs,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		)
	} else {
		if home, err := os.UserHomeDir(); err == nil {
			globs = append(globs,
				filepath.Join(home, ".cache", "ms-playwright", "chromium-*", "chrome-linux", "chrome"),
				filepath.Join(home, ".cache", "ms-playwright", "chromium-*", "chrome-mac", "Chromium.app", "Contents", "MacOS", "Chromium"),
			)
		}
		globs = append(globs,
			"/usr/bin/google-chrome",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		)
	}

	for _, pattern := range globs {
		matches, _ := filepath.Glob(pattern)
		if len(matches) > 0 {
			sort.Strings(matches)
			candidate := matches[len(matches)-1]
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				return candidate, nil
			}
		}
	}

	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "chrome", "msedge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}

	return "", errors.New("no Chromium or Chrome browser binary found; set EXTENT_BROWSER_BIN or install Playwright Chromium")
}
