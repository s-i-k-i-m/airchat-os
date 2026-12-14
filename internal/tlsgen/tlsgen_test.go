package tlsgen

import (
	"crypto/x509"
	"encoding/pem"
	"net"
	"testing"
)

func TestLoadOrCreateTLSBundle(t *testing.T) {
	dir := t.TempDir()
	b, err := LoadOrCreate(dir, []string{"10.42.0.99", "mychat.local"})
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	if len(b.CAPEM) == 0 || len(b.TLSConfig.Certificates) == 0 {
		t.Fatalf("expected CA PEM and server cert")
	}

	block, _ := pem.Decode(b.CAPEM)
	if block == nil {
		t.Fatalf("failed decoding CA PEM")
	}
	ca, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !ca.IsCA {
		t.Fatalf("invalid CA cert: %v", err)
	}

	leaf, err := x509.ParseCertificate(b.TLSConfig.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	if _, err := leaf.Verify(x509.VerifyOptions{
		DNSName: "mychat.local",
		Roots:   pool,
	}); err != nil {
		t.Fatalf("verify mychat.local failed: %v", err)
	}

	foundIP := false
	for _, ip := range leaf.IPAddresses {
		if ip.Equal(net.ParseIP("10.42.0.99")) {
			foundIP = true
		}
	}
	if !foundIP {
		t.Fatalf("expected 10.42.0.99 in SANs")
	}

	// Reload from disk should reuse same CA
	b2, err := LoadOrCreate(dir, []string{"10.42.0.99", "mychat.local"})
	if err != nil {
		t.Fatalf("reload LoadOrCreate: %v", err)
	}
	if string(b2.CAPEM) != string(b.CAPEM) {
		t.Fatalf("expected cached CA cert to be reused")
	}
}
