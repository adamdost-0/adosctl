package auth

import (
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/viper"
)

// PATProvider implements Provider using Personal Access Token authentication.
type PATProvider struct {
	token string
}

func NewPATProvider() (*PATProvider, error) {
	token := ResolvePAT()
	if token == "" {
		return nil, fmt.Errorf("PAT not configured: set ADOSCTL_PAT or explicitly persist a token with 'adosctl auth login --store-token'")
	}
	return &PATProvider{token: token}, nil
}

// ResolvePAT returns the configured PAT without logging or exposing it.
func ResolvePAT() string {
	token := viper.GetString("auth.pat")
	if token == "" {
		token = os.Getenv("ADOSCTL_PAT")
	}
	return token
}

func (p *PATProvider) Authenticate() (*http.Client, error) {
	transport, err := TLSTransport()
	if err != nil {
		return nil, fmt.Errorf("TLS configuration failed: %w", err)
	}
	return &http.Client{
		Transport: &patTransport{token: p.token, base: transport},
	}, nil
}

func (p *PATProvider) Method() Method {
	return MethodPAT
}

// patTransport injects Basic auth with empty username and PAT as password.
type patTransport struct {
	token string
	base  http.RoundTripper
}

func (t *patTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.SetBasicAuth("", t.token)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}
