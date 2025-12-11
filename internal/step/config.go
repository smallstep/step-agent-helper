package step

import (
	"os"
	"path/filepath"

	"github.com/smallstep/step-agent-helper/internal/platform"
)

// StepPathEnv defines the name of the environment variable that can overwrite
// the default configuration path.
const StepPathEnv = "STEPPATH"

// StepAgentPathEnv defines the name of the environment variable that can
// overwrite the default configuration path. It has preference over STEPPATH.
const StepAgentPathEnv = "STEP_AGENT_PATH"

// stepPath will be populated in init() with the proper STEP_AGENT_PATH or
// STEPPATH.
var stepPath string

// Path returns the path for the step configuration directory, this is
// defined by the environment variable STEPPATH or if this is not set it will
// default to '$HOME/.step'.
func Path() string {
	return stepPath
}

// SetPath sets the step path to the given path. This method is specially useful
// for testing purposes.
func SetPath(path string) {
	stepPath = path
}

// Init initializes the step agent paths.
func Init() error {
	// With STEP_AGENT_PATH, STEPPATH or running in systemd
	if stepPath = os.Getenv(StepAgentPathEnv); stepPath == "" {
		stepPath = os.Getenv(StepPathEnv)
	}
	if stepPath != "" {
		stepPath = filepath.Clean(stepPath)
		return nil
	}

	stepPath = platform.StateDir()
	return nil
}
