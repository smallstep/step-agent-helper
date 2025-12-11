package kms

import (
	"context"
	"crypto"
	"crypto/x509"
	"fmt"

	"go.step.sm/crypto/kms/apiv1"
)

type KMS struct {
	typ                   apiv1.Type
	backend               signerLoader
 	applicationTag        string //nolint:unused,nolintlint // used on darwin
}

type signerLoader interface {
	CreateSigner(req *apiv1.CreateSignerRequest) (crypto.Signer, error)
	LoadCertificate(req *apiv1.LoadCertificateRequest) (*x509.Certificate, error)
	LoadCertificateChain(req *apiv1.LoadCertificateChainRequest) ([]*x509.Certificate, error)
	Close() error
}

func New(ctx context.Context, o apiv1.Options) (*KMS, error) {
	return newKMS(ctx, o)
}

// CreateSigner creates a new [crypto.Signer] using the key passed in the
// SigningKey parameter.
func (k *KMS) CreateSigner(req *apiv1.CreateSignerRequest) (crypto.Signer, error) {
	if req.Signer != nil {
		return req.Signer, nil
	}
	if req.SigningKey == "" {
		return nil, fmt.Errorf("createSignerRequest 'signingKey' cannot be empty")
	}
	signingKey, err := createURI(req.SigningKey)
	if err != nil {
		return nil, err
	}
	return k.backend.CreateSigner(&apiv1.CreateSignerRequest{
		SigningKey: signingKey,
	})
}

// LoadCertificateChain loads the certificate chain by name.
func (k *KMS) LoadCertificateChain(req *apiv1.LoadCertificateChainRequest) ([]*x509.Certificate, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("loadCertificateChainRequest 'name' cannot be empty")
	}
	name, err := createURI(req.Name)
	if err != nil {
		return nil, err
	}
	return k.backend.LoadCertificateChain(&apiv1.LoadCertificateChainRequest{
		Name: name,
	})
}
