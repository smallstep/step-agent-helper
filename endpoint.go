package stepagenthelper

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"

	"go.step.sm/crypto/kms/apiv1"
	"go.step.sm/crypto/kms/uri"
	"go.step.sm/crypto/pemutil"

	"github.com/smallstep/step-agent-helper/internal/kms"
)

type endpoint struct {
	id       string
	name     string
	keyFile  string
	certFile string
	kms      *kms.KMS
}

func (e *endpoint) ID() string {
	return e.id
}

func (e *endpoint) Name() string {
	return e.name
}

func (e *endpoint) Signer() (crypto.Signer, error) {
	if e.keyFile == "" {
		return nil, errors.New("endpoint does not have a key")
	}

	signer, err := e.kms.CreateSigner(&apiv1.CreateSignerRequest{
		SigningKey: e.keyFile,
	})
	if err != nil {
		return nil, fmt.Errorf("failed creating endpoint signer: %w", err)
	}

	return signer, nil
}

func (e *endpoint) Certificate() (*x509.Certificate, error) {
	chain, err := e.CertificateChain()
	if err != nil {
		return nil, err
	}

	return chain[0], nil
}

func (e *endpoint) CertificateChain() ([]*x509.Certificate, error) {
	if e.certFile == "" {
		return nil, errors.New("endpoint does not have a certificate")
	}

	_, err := uri.Parse(e.certFile)
	if err != nil {
		return pemutil.ReadCertificateBundle(e.certFile)
	}

	if _, err := os.Stat(e.certFile); err == nil {
		return pemutil.ReadCertificateBundle(e.certFile)
	}

	chain, err := e.kms.LoadCertificateChain(&apiv1.LoadCertificateChainRequest{
		Name: e.certFile,
	})

	if err != nil {
		return nil, fmt.Errorf("error loading endpoint certificate chain: %w", err)
	}

	return chain, nil
}

func (e *endpoint) TLSCertificate() (tls.Certificate, error) {
	signer, err := e.Signer()
	if err != nil {
		return tls.Certificate{}, err
	}

	chain, err := e.CertificateChain()
	if err != nil {
		return tls.Certificate{}, err
	}

	tlsCert := tls.Certificate{
		PrivateKey: signer,
	}

	for _, cert := range chain {
		tlsCert.Certificate = append(tlsCert.Certificate, cert.Raw)
	}

	if len(chain) > 0 {
		tlsCert.Leaf = chain[0]
	}

	return tlsCert, nil
}

func (e *endpoint) PublicKey() (crypto.PublicKey, error) {
	signer, err := e.Signer()
	if err != nil {
		return nil, err
	}
	return signer.Public(), nil
}

func (e *endpoint) DNSNames() ([]string, error) {
	cert, err := e.Certificate()
	if err != nil {
		return nil, err
	}
	return cert.DNSNames, nil
}

func (e *endpoint) IPAddresses() ([]string, error) {
	cert, err := e.Certificate()
	if err != nil {
		return nil, err
	}
	ips := make([]string, len(cert.IPAddresses))
	for i, ip := range cert.IPAddresses {
		ips[i] = ip.String()
	}
	return ips, nil
}

func (e *endpoint) Subject() (string, error) {
	cert, err := e.Certificate()
	if err != nil {
		return "", err
	}
	return cert.Subject.String(), nil
}
