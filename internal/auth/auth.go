package auth

import (
	"fmt"
	"net/http"

	"github.com/spf13/viper"
)

// Method represents the authentication method to use.
type Method string

const (
	MethodPAT      Method = "pat"
	MethodNTLM     Method = "ntlm"
	MethodKerberos Method = "kerberos"
	MethodSSPI     Method = "sspi"
)

// Provider creates an authenticated HTTP client for the configured method.
type Provider interface {
	// Authenticate returns an http.Client configured with the appropriate auth transport.
	Authenticate() (*http.Client, error)
	// Method returns the authentication method name.
	Method() Method
}

// NewProvider creates an auth provider based on the configured method.
func NewProvider() (Provider, error) {
	method := Method(viper.GetString("auth.method"))
	switch method {
	case MethodPAT, "":
		return NewPATProvider()
	case MethodNTLM:
		return NewNTLMProvider()
	default:
		return nil, fmt.Errorf("unsupported auth method: %s", method)
	}
}
