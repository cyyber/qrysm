package network

import (
	"context"
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/theQRL/go-qrl/rpc"
	"github.com/theQRL/qrysm/network/authorization"
)

// Endpoint is an endpoint with authorization data.
type Endpoint struct {
	Url      string
	Auth     AuthorizationData
	TLSRoots *x509.CertPool
}

// AuthorizationData holds all information necessary to authorize with HTTP.
type AuthorizationData struct {
	Method authorization.Method
	Value  string
}

// Equals compares two endpoints for equality.
func (e Endpoint) Equals(other Endpoint) bool {
	return e.Url == other.Url && e.Auth.Equals(other.Auth) && e.TLSRoots.Equal(other.TLSRoots)
}

// HttpClient builds a direct HTTP client for this endpoint.
func (e Endpoint) HttpClient() *http.Client {
	client := e.executionClient()
	tr := &jwtTransport{underlyingTransport: client.Transport}
	if e.Auth.Method == authorization.Bearer {
		tr.jwtSecret = []byte(e.Auth.Value)
	}
	client.Transport = tr
	return client
}

// Redirects could forward Engine credentials to another host or downgrade to plaintext.
func (e Endpoint) executionClient() *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:       tls.VersionTLS13,
			CurvePreferences: []tls.CurveID{tls.MLKEM1024},
			RootCAs:          e.TLSRoots,
			VerifyConnection: verifyExecutionTLS,
		},
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     90 * time.Second,
	}
	return &http.Client{
		Timeout:   DefaultRPCHTTPTimeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("execution RPC redirects are forbidden")
		},
	}
}

// verifyExecutionTLS runs after regular certificate and hostname verification.
// The leaf key also determines the TLS CertificateVerify signing algorithm.
func verifyExecutionTLS(cs tls.ConnectionState) error {
	if cs.Version != tls.VersionTLS13 || cs.CurveID != tls.MLKEM1024 {
		return errors.New("execution RPC requires TLS 1.3 with ML-KEM-1024")
	}
	for _, chain := range cs.VerifiedChains {
		valid := len(chain) > 0
		for _, cert := range chain {
			key, ok := cert.PublicKey.(*mldsa.PublicKey)
			if !ok || key.Parameters() != mldsa.MLDSA87() || cert.SignatureAlgorithm != x509.MLDSA87 {
				valid = false
				break
			}
		}
		if valid {
			return nil
		}
	}
	return errors.New("execution RPC requires an ML-DSA-87 certificate chain")
}

// Equals compares two authorization data objects for equality.
func (d *AuthorizationData) Equals(other AuthorizationData) bool {
	return d.Method == other.Method && d.Value == other.Value
}

// ToHeaderValue retrieves the value of the authorization header from AuthorizationData.
func (d *AuthorizationData) ToHeaderValue() (string, error) {
	switch d.Method {
	case authorization.Basic:
		return "Basic " + d.Value, nil
	case authorization.Bearer:
		return "Bearer " + d.Value, nil
	case authorization.None:
		return "", nil
	}

	return "", errors.New("could not create HTTP header for unknown authorization method")
}

// HttpEndpoint extracts an httputils.Endpoint from the provider parameter.
func HttpEndpoint(executionProvider string) Endpoint {
	endpoint := Endpoint{
		Url: "",
		Auth: AuthorizationData{
			Method: authorization.None,
			Value:  "",
		}}

	authValues := strings.Split(executionProvider, ",")
	endpoint.Url = strings.TrimSpace(authValues[0])
	if len(authValues) > 2 {
		log.Errorf(
			"QRL execution endpoint string can contain one comma for specifying the authorization header to access the provider."+
				" String contains too many commas: %d. Skipping authorization.", len(authValues)-1)
	} else if len(authValues) == 2 {
		switch Method(strings.TrimSpace(authValues[1])) {
		case authorization.Basic:
			basicAuthValues := strings.Split(strings.TrimSpace(authValues[1]), " ")
			if len(basicAuthValues) != 2 {
				log.Errorf("Basic Authentication has incorrect format. Skipping authorization.")
			} else {
				endpoint.Auth.Method = authorization.Basic
				endpoint.Auth.Value = base64.StdEncoding.EncodeToString([]byte(basicAuthValues[1]))
			}
		case authorization.Bearer:
			bearerAuthValues := strings.Split(strings.TrimSpace(authValues[1]), " ")
			if len(bearerAuthValues) != 2 {
				log.Errorf("Bearer Authentication has incorrect format. Skipping authorization.")
			} else {
				endpoint.Auth.Method = authorization.Bearer
				endpoint.Auth.Value = bearerAuthValues[1]
			}
		case authorization.None:
			log.Errorf("Authorization has incorrect format or authorization type is not supported.")
		}
	}
	return endpoint
}

// Method returns the authorizationmethod.Method corresponding with the parameter value.
func Method(auth string) authorization.Method {
	if strings.HasPrefix(strings.ToLower(auth), "basic") {
		return authorization.Basic
	}
	if strings.HasPrefix(strings.ToLower(auth), "bearer") {
		return authorization.Bearer
	}
	return authorization.None
}

// NewHttpClientWithSecret returns a http client that utilizes
// jwt authentication.
func NewHttpClientWithSecret(secret string) *http.Client {
	return Endpoint{Auth: AuthorizationData{Method: authorization.Bearer, Value: secret}}.HttpClient()
}

// ExecutionURL validates the Engine transport before startup and on reconnect.
func (e Endpoint) ExecutionURL() (*url.URL, error) {
	u, err := url.Parse(e.Url)
	if err != nil {
		return nil, err
	}
	if e.TLSRoots != nil && u.Scheme != "https" {
		return nil, errors.New("execution TLS roots require HTTPS")
	}
	switch u.Scheme {
	case "http", "https":
		if u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return nil, errors.New("invalid execution RPC URL")
		}
		if u.Scheme == "http" {
			host := u.Hostname()
			if strings.EqualFold(host, "localhost") {
				// Avoid relying on DNS to keep plaintext traffic on loopback.
				port := u.Port()
				u.Host = "127.0.0.1"
				if port != "" {
					u.Host = net.JoinHostPort(u.Host, port)
				}
			} else if !net.ParseIP(host).IsLoopback() {
				return nil, errors.New("remote execution RPC requires post-quantum HTTPS")
			}
		}
	case "", "ipc":
		if u.Host != "" || u.Path == "" {
			return nil, errors.New("invalid execution IPC path")
		}
		// Windows also accepts remote UNC paths for named pipes.
		path := strings.ReplaceAll(u.Path, "/", `\`)
		if strings.HasPrefix(path, `\\`) && !strings.HasPrefix(strings.ToLower(path), `\\.\pipe\`) {
			return nil, errors.New("execution IPC requires a local socket or named pipe")
		}
	default:
		return nil, fmt.Errorf("no known transport for URL scheme %q", u.Scheme)
	}
	return u, nil
}

func NewExecutionRPCClient(ctx context.Context, endpoint Endpoint, headers http.Header) (*rpc.Client, error) {
	u, err := endpoint.ExecutionURL()
	if err != nil {
		return nil, err
	}
	switch u.Scheme {
	case "":
		return rpc.DialIPC(ctx, endpoint.Url)
	case "ipc":
		return rpc.DialIPC(ctx, u.Path)
	default:
		opts := []rpc.ClientOption{rpc.WithHTTPClient(endpoint.executionClient()), rpc.WithHeaders(headers)}
		if endpoint.Auth.Method == authorization.Bearer {
			secret := []byte(endpoint.Auth.Value)
			if err := ValidateJWTSecret(secret); err != nil {
				return nil, err
			}
			opts = append(opts, rpc.WithHTTPAuth(func(h http.Header) error {
				return setJWT(h, secret)
			}))
		}
		return rpc.DialOptions(ctx, u.String(), opts...)
	}
}
