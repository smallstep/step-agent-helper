//go:build !darwin

package kms

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/smallstep/step-agent-helper/internal/step"
	"go.step.sm/crypto/kms/apiv1"
	"go.step.sm/crypto/kms/tpmkms"
	"go.step.sm/crypto/kms/uri"
)

func newKMS(ctx context.Context, o apiv1.Options) (*KMS, error) {
	if o.StorageDirectory == "" {
		o.StorageDirectory = filepath.Join(step.Path(), "tpm")  
	}
	
	k, err := tpmkms.New(ctx, apiv1.Options{
		Type:             o.Type,
		StorageDirectory: o.StorageDirectory,
	})
	
	if err != nil {
		return nil, fmt.Errorf("error initializing tpmkms: %w", err)
	}
	
	return &KMS{
		typ:           apiv1.TPMKMS,
		backend:       k,
	}, nil
}

func createURI(rawuri string) (string, error) {
	u, err := uri.Parse(rawuri)
	if err != nil {
		return "", err
	}
	var name string
	if name = u.Get("name"); name == "" {
		return "", fmt.Errorf("error parsing %q: name is required", rawuri)
	}
	return uri.New(tpmkms.Scheme, u.Values).String(), nil
}
