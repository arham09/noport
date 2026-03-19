package tls

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// CertManager generates and caches TLS certificates signed by a CA.
type CertManager struct {
	ca    *CA
	cache sync.Map // map[string]*tls.Certificate
}

// NewCertManager creates a new CertManager using the given CA.
func NewCertManager(ca *CA) *CertManager {
	return &CertManager{ca: ca}
}

// GetCertificate is a tls.Config.GetCertificate callback that returns a
// certificate for the requested server name.
func (cm *CertManager) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	name := hello.ServerName
	if name == "" {
		name = "localhost"
	}

	if cached, ok := cm.cache.Load(name); ok {
		return cached.(*tls.Certificate), nil
	}

	cert, err := cm.generateLeafCert(name)
	if err != nil {
		return nil, fmt.Errorf("generating certificate for %s: %w", name, err)
	}

	actual, _ := cm.cache.LoadOrStore(name, cert)
	return actual.(*tls.Certificate), nil
}

// TLSConfig returns a tls.Config configured with this CertManager.
func (cm *CertManager) TLSConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: cm.GetCertificate,
		MinVersion:     tls.VersionTLS12,
	}
}

func (cm *CertManager) generateLeafCert(name string) (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating leaf key: %w", err)
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, fmt.Errorf("generating serial number: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   name,
			Organization: []string{"Portless"},
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().Add(24 * time.Hour),
		KeyUsage:  x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
		DNSNames: []string{name, "localhost"},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, cm.ca.Cert, &key.PublicKey, cm.ca.Key)
	if err != nil {
		return nil, fmt.Errorf("creating leaf certificate: %w", err)
	}

	cert := &tls.Certificate{
		Certificate: [][]byte{certDER, cm.ca.Cert.Raw},
		PrivateKey:  key,
	}

	return cert, nil
}
