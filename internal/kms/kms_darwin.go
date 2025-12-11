package kms

import (
	"context"
	"crypto"
	"crypto/x509"
	"fmt"

	"github.com/smallstep/step-agent-helper/internal/darwin/cryptotokenkit"
	"go.step.sm/crypto/kms/apiv1"
	"go.step.sm/crypto/kms/uri"
)

const DefaultAgentTokenName = "setoken"
const DefaultAgentBundleID = "com.smallstep.Agent"

func newKMS(ctx context.Context, o apiv1.Options) (*KMS, error) {
	k := &ctkKMS{
		tokenName: DefaultAgentTokenName,
		bundleID: DefaultAgentBundleID,
	}

	return &KMS{
		typ:           apiv1.MacKMS,
		backend:       k,
	}, nil
}


type ctkKMS struct {
	tokenName string
	bundleID string
}

func (k *ctkKMS) CreateSigner(req *apiv1.CreateSignerRequest) (crypto.Signer, error) {
	u, err := uri.Parse(req.SigningKey)
	if err != nil {
		return nil, err
	}

	name := u.Values.Get("name")
	if name == "" {
		return nil, fmt.Errorf("error parsing %q: name is required", req.SigningKey)
	}
	
	id, err := cryptotokenkit.Identity(name)
	if err != nil {
		return nil, fmt.Errorf("error loading identity: %w", err)
	}
	
	return id.Signer(), nil
}

func (k *ctkKMS) LoadCertificateChain(req *apiv1.LoadCertificateChainRequest) ([]*x509.Certificate, error) {
	u, err := uri.Parse(req.Name)
	if err != nil {
		return nil, err
	}

	name := u.Values.Get("name")
	if name == "" {
		return nil, fmt.Errorf("error parsing %q: name is required", req.Name)
	}
	
	id, err := cryptotokenkit.Identity(name)
	if err != nil {
		return nil, fmt.Errorf("error loading identity: %w", err)
	}

	// FIXME(josh): we need a reliable way to load the intermediate from the keychain
	return []*x509.Certificate{id.Certificate()}, nil
}

func (k *ctkKMS) Close() error {
	return nil
}

func createURI(rawuri string) (string, error) {
	return rawuri, nil
}
