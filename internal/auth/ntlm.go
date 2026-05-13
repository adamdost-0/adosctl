package auth

import (
	"fmt"
	"net/http"
	"os"

	"github.com/Azure/go-ntlmssp"
	"github.com/spf13/viper"
)

// NTLMProvider implements Provider using NTLM authentication.
type NTLMProvider struct {
	username string
	password string
	domain   string
}

func NewNTLMProvider() (*NTLMProvider, error) {
	username := viper.GetString("auth.username")
	if username == "" {
		username = os.Getenv("ADOSCTL_USERNAME")
	}
	password := viper.GetString("auth.password")
	if password == "" {
		password = os.Getenv("ADOSCTL_PASSWORD")
	}
	domain := viper.GetString("auth.domain")
	if domain == "" {
		domain = os.Getenv("ADOSCTL_DOMAIN")
	}

	if username == "" || password == "" {
		return nil, fmt.Errorf("NTLM requires username and password: set ADOSCTL_USERNAME and ADOSCTL_PASSWORD")
	}

	return &NTLMProvider{
		username: username,
		password: password,
		domain:   domain,
	}, nil
}

func (p *NTLMProvider) Authenticate() (*http.Client, error) {
	baseTransport, err := TLSTransport()
	if err != nil {
		return nil, fmt.Errorf("TLS configuration failed: %w", err)
	}

	transport := &ntlmssp.Negotiator{
		RoundTripper: baseTransport,
	}

	return &http.Client{
		Transport: &ntlmTransport{
			negotiator: transport,
			username:   p.username,
			password:   p.password,
			domain:     p.domain,
		},
	}, nil
}

func (p *NTLMProvider) Method() Method {
	return MethodNTLM
}

// ntlmTransport injects NTLM credentials into each request.
type ntlmTransport struct {
	negotiator *ntlmssp.Negotiator
	username   string
	password   string
	domain     string
}

func (t *ntlmTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	if t.domain != "" {
		req.SetBasicAuth(t.domain+"\\"+t.username, t.password)
	} else {
		req.SetBasicAuth(t.username, t.password)
	}
	return t.negotiator.RoundTrip(req)
}
