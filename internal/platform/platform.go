package platform

import "os"

func isDirectory(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func StateDir() string {
	return stateDir()
}
