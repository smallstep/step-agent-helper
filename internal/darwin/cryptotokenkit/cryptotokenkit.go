//go:build cgo && darwin

//nolint:gocritic // incorrect "dupImport" warning (https://github.com/go-critic/go-critic/issues/845)
package cryptotokenkit

import (
	"crypto"
	"crypto/x509"
	"errors"
	"fmt"
	"math/big"

	cf "github.com/smallstep/step-agent-helper/internal/darwin/corefoundation"
	"github.com/smallstep/step-agent-helper/internal/darwin/security"
)

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework CryptoTokenKit
#import "ctk.h"
#import "../common/identity.h"
*/
import "C"

const (
	AgentTokenName = "setoken"
	AgentBundleID  = "com.smallstep.Agent"
)

type identity struct {
	certificate *x509.Certificate
	signer      crypto.Signer
}

func (i *identity) Certificate() *x509.Certificate {
	return i.certificate
}

func (i *identity) Public() crypto.PublicKey {
	return i.signer.Public()
}

func (i *identity) Valid() bool {
	if i.certificate == nil || i.signer == nil {
		return false
	}

	pub, ok := i.certificate.PublicKey.(interface {
		Equal(crypto.PublicKey) bool
	})
	if !ok {
		return false
	}
	return pub.Equal(i.signer.Public())
}

func (i *identity) Signer() crypto.Signer {
	return i.signer
}

func (i *identity) String() string {
	if i.Valid() {
		return i.certificate.Subject.CommonName
	}

	return fmt.Sprintf("<invalid (certificate: %s, signer: %s)>", i.certificate.Subject.CommonName, i.signer)
}

func Identity(name string) (*identity, error) {
	tokenID, err := cf.NewString(fmt.Sprintf("%s.Token:%s", AgentBundleID, AgentTokenName))
	if err != nil {
		return nil, err
	}
	defer tokenID.Release()

	label, err := cf.NewString(name)
	if err != nil {
		return nil, err
	}
	defer label.Release()

	query := cf.Dictionary{
		security.KSecClass:     security.KSecClassIdentity,
		security.KSecAttrLabel: label,
		// narrow search to just the agent token
		security.KSecAttrTokenID: tokenID,
		// CTK identities use a special access group
		security.KSecAttrAccessGroup: security.KSecAttrAccessGroupToken,
		security.KSecReturnRef:       cf.True,
		security.KSecMatchLimit:      security.KSecMatchLimitOne,
	}

	cfQuery, err := cf.NewDictionary(query)
	if err != nil {
		return nil, err
	}
	defer cfQuery.Release()

	var result cf.TypeRef
	if err := security.SecItemCopyMatching(cfQuery, &result); err != nil {
		if errors.Is(err, security.ErrNotFound) {
			return nil, fmt.Errorf("macOS SecItemCopyMatching failed did not return results")
		}
		return nil, fmt.Errorf("macOS SecItemCopyMatching for CTK identities failed: %w", err)
	}

	ref := security.NewSecIdentityRef(result)
	ref.Retain()

	keyRef, err := ref.SecKeyRef()
	if err != nil {
		return nil, err
	}

	signer, err := keyRef.Signer()
	if err != nil {
		return nil, err
	}

	certRef, err := ref.SecCertificateRef()
	if err != nil {
		return nil, err
	}

	certificate, err := certRef.Certificate()
	if err != nil {
		return nil, err
	}

	return &identity{
		signer:      signer,
		certificate: certificate,
	}, nil
}

func Identities() ([]*identity, error) {
	tokenID, err := cf.NewString(fmt.Sprintf("%s.Token:%s", AgentBundleID, AgentTokenName))
	if err != nil {
		return nil, err
	}
	defer tokenID.Release()

	query := cf.Dictionary{
		security.KSecClass: security.KSecClassIdentity,
		// narrow search to just the agent token
		security.KSecAttrTokenID: tokenID,
		// CTK identities use a special access group
		security.KSecAttrAccessGroup: security.KSecAttrAccessGroupToken,
		security.KSecReturnRef:       cf.True,
		security.KSecMatchLimit:      security.KSecMatchLimitAll,
	}

	cfQuery, err := cf.NewDictionary(query)
	if err != nil {
		return nil, err
	}
	defer cfQuery.Release()

	var result cf.TypeRef
	if err := security.SecItemCopyMatching(cfQuery, &result); err != nil {
		if errors.Is(err, security.ErrNotFound) {
			return []*identity{}, nil
		}
		return nil, fmt.Errorf("macOS SecItemCopyMatching for CTK identities failed: %w", err)
	}

	array := cf.NewArrayRef(result)
	defer array.Release()

	identities := make([]*identity, array.Len())
	for i := 0; i < array.Len(); i++ {
		item := array.Get(i)
		ref := security.NewSecIdentityRef(item)
		ref.Retain()

		keyRef, err := ref.SecKeyRef()
		if err != nil {
			return nil, err
		}

		signer, err := keyRef.Signer()
		if err != nil {
			return nil, err
		}

		certRef, err := ref.SecCertificateRef()
		if err != nil {
			return nil, err
		}

		certificate, err := certRef.Certificate()
		if err != nil {
			return nil, err
		}

		identities[i] = &identity{
			signer:      signer,
			certificate: certificate,
		}
	}

	return identities, nil
}

// encodeSerialNumber encodes the serial number of a certificate in ASN.1.
// Negative serial numbers are not allowed.
func encodeSerialNumber(s *big.Int) []byte {
	if s.Sign() == 0 {
		return []byte{0x00}
	}
	b := s.Bytes()
	if b[0]&0x80 != 0 {
		// Pad this with 0x00 in order to stop it looking like a negative number.
		return append([]byte{0x00}, b...)
	}
	return b
}
