package auth

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/viper"
)

// TLSTransport builds an http.Transport with the configured TLS settings.
// Supports custom CA certificates (for DoD PKI, self-signed, or air-gapped environments)
// and optional TLS verification skip for initial setup/testing.
func TLSTransport() (*http.Transport, error) {
	tlsConfig := &tls.Config{}

	// Handle --insecure-skip-verify / tls.insecure_skip_verify
	if viper.GetBool("tls.insecure_skip_verify") {
		fmt.Fprintln(os.Stderr, "WARNING: TLS certificate verification is disabled. This is insecure and should only be used for initial setup/testing.")
		tlsConfig.InsecureSkipVerify = true
	}

	// Handle --ca-cert / tls.ca_cert / ADOSCTL_CA_CERT
	caCertPath := viper.GetString("tls.ca_cert")
	if caCertPath == "" {
		caCertPath = os.Getenv("ADOSCTL_CA_CERT")
	}

	if caCertPath != "" {
		pool, err := loadCACertPool(caCertPath)
		if err != nil {
			return nil, err
		}
		tlsConfig.RootCAs = pool
	}

	return &http.Transport{
		TLSClientConfig: tlsConfig,
	}, nil
}

// loadCACertPool loads CA certificates from a PEM file and appends them
// to the system cert pool. This means DoD CAs work alongside system CAs
// rather than replacing them.
func loadCACertPool(path string) (*x509.CertPool, error) {
	caCert, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read CA certificate file %q: %w", path, err)
	}

	// Start with system certs so we don't break connectivity to other services
	pool, err := x509.SystemCertPool()
	if err != nil {
		// On some systems SystemCertPool isn't available — start empty
		pool = x509.NewCertPool()
	}

	if !pool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("CA certificate file %q contains no valid PEM certificates", path)
	}

	return pool, nil
}
