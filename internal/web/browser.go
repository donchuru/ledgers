package web

import (
	"errors"
	"os/exec"
)

// openBrowser shows url in a Chrome or Chromium app window (no tabs or
// address bar) when one is installed, otherwise in the default browser
func openBrowser(goos, url string) error {
	if goos == "darwin" {
		// open returns once the app is up, and fails if Chrome isn't installed
		if exec.Command("open", "-na", "Google Chrome", "--args", "--app="+url).Run() == nil {
			return nil
		}
		return exec.Command("open", url).Run()
	}

	args, err := linuxBrowser(url)
	if err != nil {
		return err
	}
	// a browser started from here can run until it's closed, so don't wait for it
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// linuxBrowser returns the command that opens url outside macOS
func linuxBrowser(url string) ([]string, error) {
	for _, chrome := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if _, err := exec.LookPath(chrome); err == nil {
			return []string{chrome, "--app=" + url}, nil
		}
	}
	if _, err := exec.LookPath("xdg-open"); err == nil {
		return []string{"xdg-open", url}, nil
	}
	return nil, errors.New("no browser found: install Chrome or Chromium, or xdg-utils to use your default browser")
}
