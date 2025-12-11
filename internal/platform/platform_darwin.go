package platform

import (
	"path/filepath"

	"github.com/adrg/xdg"
)

func stateDir() string {
	return filepath.Join(xdg.DataHome, "Smallstep")
}

