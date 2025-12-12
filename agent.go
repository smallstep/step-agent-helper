package stepagenthelper

import (
	"context"
	"fmt"

	"go.step.sm/crypto/kms/apiv1"

	"github.com/smallstep/step-agent-helper/internal/agent"
	"github.com/smallstep/step-agent-helper/internal/kms"
	"github.com/smallstep/step-agent-helper/internal/step"
)

type Agent struct {
	binaryPath string
	kms        *kms.KMS
}

func New(ctx context.Context) (*Agent, error) {
	step.Init()

	kms, err := kms.New(ctx, apiv1.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize KMS: %w", err)
	}

	return &Agent{
		kms: kms,
	}, nil
}

func (a *Agent) Endpoints(ctx context.Context) ([]*endpoint, error) {
	cfg, err := agent.NewConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not find agent binary: %w", err)
	}

	endpoints := make([]*endpoint, len(cfg.Endpoints))

	for i, ep := range cfg.Endpoints {
		endpoints[i] = &endpoint{
			id:       ep.ID,
			name:     ep.Name,
			keyFile:  ep.CertificateInfo.KeyURI,
			certFile: ep.CertificateInfo.CrtFile,
			kms:      a.kms,
		}
	}

	return endpoints, nil
}

func (a *Agent) Endpoint(ctx context.Context, name string) (*endpoint, error) {
	endpoints, err := a.Endpoints(ctx)
	if err != nil {
		return nil, err
	}

	for _, ep := range endpoints {
		if ep.Name() == name {
			return ep, nil
		}
	}

	return nil, fmt.Errorf("endpoint %q does not exist", name)
}
