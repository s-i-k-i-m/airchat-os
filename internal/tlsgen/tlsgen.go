package tlsgen

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Bundle holds a loaded TLS certificate and the Root CA PEM for optional client trust.
type Bundle struct {
	TLSConfig *tls.Config
	CAPEM     []byte
}

// LoadOrCreate loads or generates a local CA + Leaf certificate covering all provided
// hostnames and IPv4 addresses (required so mobile browsers enable mic/camera over HTTPS).
func LoadOrCreate(dataDir string, extraHosts []string) (*Bundle, error) {
	hosts, ips := collectSANs(extraHosts)

	var tlsDir string
	if dataDir != "" {
		tlsDir = filepath.Join(dataDir, "tls")
		_ = os.MkdirAll(tlsDir, 0o700)
	}

	if tlsDir != "" {
		if b, ok := tryLoadValid(tlsDir, hosts, ips); ok {
			return b, nil
		}
	}

	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	caSerial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	caTmpl := &x509.Certificate{
		SerialNumber: caSerial,
		Subject: pkix.Name{
			CommonName:   "AirChatOS Local Root CA",
			Organization: []string{"AirChatOS"},
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		return nil, err
	}

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	leafSerial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	leafTmpl := &x509.Certificate{
		SerialNumber: leafSerial,
		Subject: pkix.Name{
			CommonName:   "AirChatOS Local Server",
			Organization: []string{"AirChatOS"},
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(825 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              hosts,
		IPAddresses:           ips,
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}

	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	leafPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	leafKeyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		return nil, err
	}
	leafKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: leafKeyDER})

	if tlsDir != "" {
		_ = os.WriteFile(filepath.Join(tlsDir, "ca.crt"), caPEM, 0o644)
		_ = os.WriteFile(filepath.Join(tlsDir, "server.crt"), append(append([]byte{}, leafPEM...), caPEM...), 0o644)
		_ = os.WriteFile(filepath.Join(tlsDir, "server.key"), leafKeyPEM, 0o600)
	}

	cert, err := tls.X509KeyPair(append(append([]byte{}, leafPEM...), caPEM...), leafKeyPEM)
	if err != nil {
		return nil, err
	}

	return &Bundle{
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{cert},
		},
		CAPEM: caPEM,
	}, nil
}

func tryLoadValid(tlsDir string, wantHosts []string, wantIPs []net.IP) (*Bundle, bool) {
	caPEM, err := os.ReadFile(filepath.Join(tlsDir, "ca.crt"))
	if err != nil {
		return nil, false
	}
	certPEM, err := os.ReadFile(filepath.Join(tlsDir, "server.crt"))
	if err != nil {
		return nil, false
	}
	keyPEM, err := os.ReadFile(filepath.Join(tlsDir, "server.key"))
	if err != nil {
		return nil, false
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil || len(pair.Certificate) == 0 {
		return nil, false
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || time.Now().Add(30*24*time.Hour).After(leaf.NotAfter) {
		return nil, false
	}
	for _, h := range wantHosts {
		if !slices.Contains(leaf.DNSNames, h) {
			return nil, false
		}
	}
	for _, ip := range wantIPs {
		found := false
		for _, existing := range leaf.IPAddresses {
			if existing.Equal(ip) {
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	return &Bundle{
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{pair},
		},
		CAPEM: caPEM,
	}, true
}

func collectSANs(extra []string) (hosts []string, ips []net.IP) {
	hostSet := map[string]bool{
		"localhost":     true,
		"chat.local":    true,
		"airchat.local": true,
	}
	ipSet := map[string]net.IP{
		"127.0.0.1":     net.ParseIP("127.0.0.1"),
		"10.42.0.1":     net.ParseIP("10.42.0.1"),
		"192.168.137.1": net.ParseIP("192.168.137.1"),
	}

	for _, raw := range extra {
		h := strings.TrimSpace(strings.Split(raw, ":")[0])
		if h == "" {
			continue
		}
		if ip := net.ParseIP(h); ip != nil {
			ipSet[ip.String()] = ip
		} else {
			hostSet[strings.ToLower(h)] = true
		}
	}

	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok {
				if ip4 := ipNet.IP.To4(); ip4 != nil {
					ipSet[ip4.String()] = ip4
				}
			}
		}
	}

	for h := range hostSet {
		hosts = append(hosts, h)
	}
	for _, ip := range ipSet {
		ips = append(ips, ip)
	}
	slices.Sort(hosts)
	slices.SortFunc(ips, func(a, b net.IP) int {
		return strings.Compare(a.String(), b.String())
	})
	return hosts, ips
}
