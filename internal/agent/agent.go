package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Config struct {
	ID                     string               `json:"id,omitempty"`
	HostID                 string               `json:"hostId,omitempty"`
	TeamID                 string               `json:"teamId,omitempty"`
	CertificateAuthorities []CertificateAuthority `json:"certificateAuthorities,omitempty"`
	Endpoints              []Endpoint     `json:"endpoints,omitempty"`
}

// CertificateAuthority represents a configured certificate authority.
type CertificateAuthority struct {
	ID          string `json:"id,omitempty"`
	URL         string `json:"url,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

// Endpoint represents an endpoint from the agent configuration.
type Endpoint struct {
	ID              string           `json:"id,omitempty"`
	Name            string           `json:"name,omitempty"`
	AuthorityID     string           `json:"authorityId,omitempty"`
	Provisioner     string           `json:"provisioner,omitempty"`
	CertificateInfo *CertificateInfo  `json:"certificateInfo,omitempty"`
	KeyInfo         *KeyInfo   `json:"keyInfo,omitempty"`
	DisplayName     string           `json:"displayName,omitempty"`
}

// CertificateInfo contains certificate configuration for an endpoint.
type CertificateInfo struct {
	Type     string `json:"type,omitempty"`
	Duration string `json:"duration,omitempty"`
	CrtFile  string `json:"crtFile,omitempty"`
	KeyFile  string `json:"keyFile,omitempty"`
	RootFile string `json:"rootFile,omitempty"`
	CrtURI string `json:"crtUri,omitempty"`
	KeyURI string `json:"keyUri,omitempty"`
}

// KeyInfo contains key configuration for an endpoint.
type KeyInfo struct {
	Type       string `json:"type,omitempty"`
	Format     string `json:"format,omitempty"`
	Protection string `json:"protection,omitempty"`
}

func NewConfig(ctx context.Context) (*Config, error) {
	exe, err := getAgentBinary()
	if err != nil {
		return nil, err
	}
	
	cmd := exec.CommandContext(ctx, exe, "config")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("failed getting agent configuration: timed out")
		}
		return nil, fmt.Errorf("failed getting agent configuration: %s", stderr)
	}

	var cfg Config
	if err := json.Unmarshal(stdout.Bytes(), &cfg); err != nil {
		return nil, fmt.Errorf("failed parsing agent configuration: %w", err)
	}

	return &cfg, nil
}

func getAgentBinary() (string, error) {
	for _, name := range []string{"step-agent-plugin", "SmallspteAgent", "smallstep-agent.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}

	paths := []string{"/usr/bin/step-agent-plugin", "/usr/local/bin/step-agent-plugin"}
	switch runtime.GOOS {
	case "darwin":
		paths = append(paths, "/Applications/SmallstepAgent.app/Contents/MacOS/SmallstepAgent")
	case "windows":
		programFiles := os.Getenv("PROGRAMFILES")
		paths = append(paths, filepath.Join(programFiles, "Smallstep", "SmallstepApp", "smallstep-agent.exe"))
	}

	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			// Check if it's executable
			if info.Mode()&0111 != 0 {
				return path, nil
			}
		}
	}

	return "", errors.New("agent binary not found")
}
