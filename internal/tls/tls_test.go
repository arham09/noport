package tls

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadOrCreateCA(t *testing.T) {
	caDir := t.TempDir()

	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)
	require.NotNil(t, ca)

	assert.Equal(t, "Portless Local CA", ca.Cert.Subject.CommonName)
	assert.True(t, ca.Cert.IsCA)
	assert.NotNil(t, ca.Key)
	assert.NotEmpty(t, ca.CertPEM)
}

func TestLoadExistingCA(t *testing.T) {
	caDir := t.TempDir()

	ca1, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	ca2, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	// Should load the same CA
	assert.Equal(t, ca1.Cert.SerialNumber, ca2.Cert.SerialNumber)
}

func TestCertManagerGetCertificate(t *testing.T) {
	caDir := t.TempDir()
	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	cm := NewCertManager(ca)

	hello := &tls.ClientHelloInfo{ServerName: "myapp.localhost"}
	cert, err := cm.GetCertificate(hello)
	require.NoError(t, err)
	require.NotNil(t, cert)

	// Parse the leaf certificate
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	require.NoError(t, err)

	assert.Equal(t, "myapp.localhost", leaf.Subject.CommonName)
	assert.Contains(t, leaf.DNSNames, "myapp.localhost")
	assert.Contains(t, leaf.DNSNames, "localhost")
}

func TestCertManagerCaching(t *testing.T) {
	caDir := t.TempDir()
	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	cm := NewCertManager(ca)

	hello := &tls.ClientHelloInfo{ServerName: "myapp.localhost"}
	cert1, err := cm.GetCertificate(hello)
	require.NoError(t, err)

	cert2, err := cm.GetCertificate(hello)
	require.NoError(t, err)

	// Should be the same pointer (cached)
	assert.Same(t, cert1, cert2)
}

func TestTLSRoundTrip(t *testing.T) {
	caDir := t.TempDir()
	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	cm := NewCertManager(ca)

	// Create a TLS listener
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	tlsLn := tls.NewListener(ln, cm.TLSConfig())

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello tls"))
	})

	srv := &http.Server{Handler: handler}
	go srv.Serve(tlsLn)
	defer srv.Close()

	// Create client that trusts our CA
	certPool := x509.NewCertPool()
	certPool.AddCert(ca.Cert)

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:    certPool,
				ServerName: "localhost",
			},
		},
	}

	resp, err := client.Get(fmt.Sprintf("https://%s", ln.Addr().String()))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTLSDialVerify(t *testing.T) {
	caDir := t.TempDir()
	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	cm := NewCertManager(ca)

	// Start a TLS listener
	listener, err := tls.Listen("tcp", "127.0.0.1:0", cm.TLSConfig())
	require.NoError(t, err)
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		conn.Write([]byte("hello"))
		conn.Close()
	}()

	// Dial and verify certificate
	certPool := x509.NewCertPool()
	certPool.AddCert(ca.Cert)

	conn, err := tls.Dial("tcp", listener.Addr().String(), &tls.Config{
		RootCAs:    certPool,
		ServerName: "localhost",
	})
	require.NoError(t, err)
	defer conn.Close()

	// Verify connection state
	state := conn.ConnectionState()
	assert.True(t, state.HandshakeComplete)

	buf := make([]byte, 10)
	n, err := conn.Read(buf)
	_ = err // EOF is fine
	assert.Equal(t, "hello", string(buf[:n]))
}

func TestCertPathHelper(t *testing.T) {
	path := CertPath("/tmp/test")
	assert.Equal(t, "/tmp/test/ca.pem", path)
}

// Test with net.Listener to ensure the address format is correct
func TestTLSListenerAddr(t *testing.T) {
	caDir := t.TempDir()
	ca, err := LoadOrCreateCA(caDir)
	require.NoError(t, err)

	cm := NewCertManager(ca)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	tlsLn := tls.NewListener(ln, cm.TLSConfig())
	defer tlsLn.Close()

	assert.NotNil(t, tlsLn.Addr())
}
