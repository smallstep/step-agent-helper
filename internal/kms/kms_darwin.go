package kms

import (
	"context"
	"fmt"
	"net/url"

	"go.step.sm/crypto/kms/apiv1"
	"go.step.sm/crypto/kms/mackms"
	"go.step.sm/crypto/kms/uri"
)

// defaultTag is the default tag attribute (kSecAttrApplicationTag) added to all
// the keys. It mirrors that from go.step.sm/crypto/kms/mackms
const defaultTag = "com.smallstep.crypto"

func newKMS(ctx context.Context, o apiv1.Options) (*KMS, error) {
	k, err := mackms.New(ctx, apiv1.Options{})
	if err != nil {
		return nil, fmt.Errorf("error initializing mackms: %w", err)
	}

	return &KMS{
		typ:                   apiv1.MacKMS,
		backend:               k,
		applicationTag:        defaultTag,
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
	v := url.Values{
		"label": []string{name},
	}

	if s := u.Get("hash"); s != "" {
		v.Set("hash", s)
	}
	if s := u.Get("tag"); s != "" {
		v.Set("tag", s)
	}
	if u.GetBool("se") {
		v.Set("se", "true")
	}
	if s := u.Get("keychain"); s != "" {
		v.Set("keychain", s)
	}

	return uri.New(mackms.Scheme, v).String(), nil
}
