package network

import (
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/pkg/errors"
)

// DefaultRPCHTTPTimeout for HTTP requests via an RPC connection to an execution node.
const DefaultRPCHTTPTimeout = time.Second * 30

// ParseJWTSecret decodes a hex-encoded 64-byte QRL Engine API secret.
func ParseJWTSecret(input string) ([]byte, error) {
	data := strings.TrimSpace(input)
	if data == "" {
		return nil, errors.New("JWT secret cannot be empty")
	}
	if strings.HasPrefix(data, "0x") || strings.HasPrefix(data, "0X") {
		data = data[2:]
	}
	if len(data) != 2*sha512.Size {
		return nil, errors.New("HS512 JWT secret must contain exactly 128 hexadecimal digits")
	}
	secret, err := hex.DecodeString(data)
	if err != nil {
		return nil, errors.New("HS512 JWT secret contains invalid hexadecimal digits")
	}
	return secret, nil
}

// ValidateJWTSecret checks a decoded HS512 key before it is used to sign Engine API requests.
func ValidateJWTSecret(secret []byte) error {
	if len(secret) != sha512.Size {
		return errors.New("HS512 JWT secret must be exactly 64 bytes")
	}
	return nil
}

// jwtTransport signs outgoing QRL Engine API requests with HS512 when configured.
type jwtTransport struct {
	underlyingTransport http.RoundTripper
	jwtSecret           []byte
}

// RoundTrip ensures our transport implements http.RoundTripper interface from the
// standard library. When used as the transport for an HTTP client, the code below
// will run every time our client makes an HTTP request. This is used to inject
// an JWT bearer token in the Authorization request header of every outgoing request
// our HTTP client makes.
func (t *jwtTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Direct HTTP clients also need the Engine endpoint checks before
	// transmitting credentials. Keep the caller's request immutable.
	u, err := (Endpoint{Url: req.URL.String()}).ExecutionURL()
	if err != nil {
		return nil, err
	}
	req = req.Clone(req.Context())
	req.URL = u
	if t.jwtSecret != nil {
		if err := setJWT(req.Header, t.jwtSecret); err != nil {
			return nil, err
		}
	}
	return t.underlyingTransport.RoundTrip(req)
}

func setJWT(headers http.Header, secret []byte) error {
	if err := ValidateJWTSecret(secret); err != nil {
		return err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{
		"iat": time.Now().Unix(),
	})
	tokenString, err := token.SignedString(secret)
	if err != nil {
		return errors.Wrap(err, "could not produce signed JWT token")
	}
	headers.Set("Authorization", "Bearer "+tokenString)
	return nil
}
