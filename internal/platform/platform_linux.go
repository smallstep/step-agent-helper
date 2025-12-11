package platform

import (
	"os"
	"path/filepath"
	"strings"
)

func isFlatpak() bool {
	return os.Getenv("container") == "flatpak"
}

func runDir() (dir string) {
	if dir = os.Getenv("RUNTIME_DIRECTORY"); dir != "" {
		dir = strings.Split(dir, ":")[0] // systemd joins multiple directories with a colon

		return
	}

	if dir = os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		if isFlatpak() {
			dir = filepath.Join(dir, "app", "com.smallstep.Smallstep")
		}

		return
	}

	if dir = "/run"; !isDirectory(dir) {
		dir = "/var/run" // fallback
	}

	return
}

func stateDir() (dir string) {
	if dir = os.Getenv("STATE_DIRECTORY"); dir != "" {
		dir = strings.Split(dir, ":")[0] // systemd joins multiple directories with a colon

		return
	}

	if dir = os.Getenv("XDG_CONFIG_HOME"); dir == "" {
		dir = filepath.Join(runDir(), "step-agent")
	} else {
		dir = filepath.Join(dir, "step-agent")
	}

	return
}
