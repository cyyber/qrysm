package network

import (
	"bytes"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	logTest "github.com/sirupsen/logrus/hooks/test"
	"github.com/theQRL/go-qrl/rpc"
	"github.com/theQRL/qrysm/network/authorization"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

func TestToHeaderValue(t *testing.T) {
	t.Run("None", func(t *testing.T) {
		data := &AuthorizationData{
			Method: authorization.None,
			Value:  "foo",
		}
		header, err := data.ToHeaderValue()
		require.NoError(t, err)
		assert.Equal(t, "", header)
	})
	t.Run("Basic", func(t *testing.T) {
		data := &AuthorizationData{
			Method: authorization.Basic,
			Value:  "foo",
		}
		header, err := data.ToHeaderValue()
		require.NoError(t, err)
		assert.Equal(t, "Basic foo", header)
	})
	t.Run("Bearer", func(t *testing.T) {
		data := &AuthorizationData{
			Method: authorization.Bearer,
			Value:  "foo",
		}
		header, err := data.ToHeaderValue()
		require.NoError(t, err)
		assert.Equal(t, "Bearer foo", header)
	})
	t.Run("Unknown", func(t *testing.T) {
		data := &AuthorizationData{
			Method: 99,
			Value:  "foo",
		}
		_, err := data.ToHeaderValue()
		require.NotNil(t, err)
	})
}

func TestMethod(t *testing.T) {
	t.Run("None", func(t *testing.T) {
		method := Method("")
		assert.Equal(t, authorization.None, method)
		method = Method("foo")
		assert.Equal(t, authorization.None, method)
	})
	t.Run("Basic", func(t *testing.T) {
		method := Method("Basic")
		assert.Equal(t, authorization.Basic, method)
	})
	t.Run("Basic different text case", func(t *testing.T) {
		method := Method("bAsIc")
		assert.Equal(t, authorization.Basic, method)
	})
	t.Run("Bearer", func(t *testing.T) {
		method := Method("Bearer")
		assert.Equal(t, authorization.Bearer, method)
	})
	t.Run("Bearer different text case", func(t *testing.T) {
		method := Method("bEaReR")
		assert.Equal(t, authorization.Bearer, method)
	})
}

func TestEndpointEquals(t *testing.T) {
	e := Endpoint{
		Url: "Url",
		Auth: AuthorizationData{
			Method: authorization.Basic,
			Value:  "Basic username:password",
		},
	}

	t.Run("equal", func(t *testing.T) {
		other := Endpoint{
			Url: "Url",
			Auth: AuthorizationData{
				Method: authorization.Basic,
				Value:  "Basic username:password",
			},
		}
		assert.Equal(t, true, e.Equals(other))
	})
	t.Run("different URL", func(t *testing.T) {
		other := Endpoint{
			Url: "Different",
			Auth: AuthorizationData{
				Method: authorization.Basic,
				Value:  "Basic username:password",
			},
		}
		assert.Equal(t, false, e.Equals(other))
	})
	t.Run("different auth data", func(t *testing.T) {
		other := Endpoint{
			Url: "Url",
			Auth: AuthorizationData{
				Method: authorization.Bearer,
				Value:  "Bearer token",
			},
		}
		assert.Equal(t, false, e.Equals(other))
	})
}

func TestAuthorizationDataEquals(t *testing.T) {
	d := AuthorizationData{
		Method: authorization.Basic,
		Value:  "username:password",
	}

	t.Run("equal", func(t *testing.T) {
		other := AuthorizationData{
			Method: authorization.Basic,
			Value:  "username:password",
		}
		assert.Equal(t, true, d.Equals(other))
	})
	t.Run("different method", func(t *testing.T) {
		other := AuthorizationData{
			Method: authorization.None,
			Value:  "username:password",
		}
		assert.Equal(t, false, d.Equals(other))
	})
	t.Run("different value", func(t *testing.T) {
		other := AuthorizationData{
			Method: authorization.Basic,
			Value:  "different:different",
		}
		assert.Equal(t, false, d.Equals(other))
	})
}

func TestHttpEndpoint(t *testing.T) {
	hook := logTest.NewGlobal()
	url := "http://test"

	t.Run("URL", func(t *testing.T) {
		endpoint := HttpEndpoint(url)
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
	})
	t.Run("URL with separator", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
	})
	t.Run("URL with whitespace", func(t *testing.T) {
		endpoint := HttpEndpoint("   " + url + "   ,")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
	})
	t.Run("Basic auth", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",Basic username:password")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.Basic, endpoint.Auth.Method)
		assert.Equal(t, "dXNlcm5hbWU6cGFzc3dvcmQ=", endpoint.Auth.Value)
	})
	t.Run("Basic auth with whitespace", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",   Basic username:password   ")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.Basic, endpoint.Auth.Method)
		assert.Equal(t, "dXNlcm5hbWU6cGFzc3dvcmQ=", endpoint.Auth.Value)
	})
	t.Run("Basic auth with incorrect format", func(t *testing.T) {
		hook.Reset()
		endpoint := HttpEndpoint(url + ",Basic username:password foo")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
		assert.LogsContain(t, hook, "Skipping authorization")
	})
	t.Run("Bearer auth", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",Bearer token")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.Bearer, endpoint.Auth.Method)
		assert.Equal(t, "token", endpoint.Auth.Value)
	})
	t.Run("Bearer auth with whitespace", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",   Bearer token   ")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.Bearer, endpoint.Auth.Method)
		assert.Equal(t, "token", endpoint.Auth.Value)
	})
	t.Run("Bearer auth with incorrect format", func(t *testing.T) {
		hook.Reset()
		endpoint := HttpEndpoint(url + ",Bearer token foo")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
		assert.LogsContain(t, hook, "Skipping authorization")
	})
	t.Run("Too many separators", func(t *testing.T) {
		endpoint := HttpEndpoint(url + ",Bearer token,foo")
		assert.Equal(t, url, endpoint.Url)
		assert.Equal(t, authorization.None, endpoint.Auth.Method)
		assert.LogsContain(t, hook, "Skipping authorization")
	})
}

func TestExecutionURL(t *testing.T) {
	u, err := HttpEndpoint("http://localhost:8551").ExecutionURL()
	require.NoError(t, err)
	assert.Equal(t, "http://127.0.0.1:8551", u.String())

	for _, endpoint := range []string{
		"/tmp/gqrl.ipc", "ipc:///tmp/gqrl.ipc", "\\\\.\\pipe\\gqrl.ipc",
		"http://127.0.0.1:8551", "http://[::1]:8551", "https://engine.example:8551",
	} {
		_, err := HttpEndpoint(endpoint).ExecutionURL()
		require.NoError(t, err, endpoint)
	}
	for _, endpoint := range []string{
		"", "http://", "http://localhost.example", "http://engine.example", "http://192.0.2.1",
		"http://0.0.0.0:8551", "http://[::]", "https://user@engine.example",
		"ws://127.0.0.1:8551", "ipc://remote/socket", `\\server\pipe\gqrl.ipc`,
	} {
		if _, err := HttpEndpoint(endpoint).ExecutionURL(); err == nil {
			t.Errorf("unexpectedly accepted %q", endpoint)
		}
	}
}

type ipcEngine struct{}

func (ipcEngine) Hello() string { return "ok" }

func TestExecutionRPCIPC(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix domain socket")
	}
	// Use a short relative path even in deeply nested Bazel sandboxes.
	t.Chdir(t.TempDir())
	listener, server, err := rpc.StartIPCEndpoint("gqrl.ipc", []rpc.API{
		{Namespace: "engine", Service: ipcEngine{}, Authenticated: true},
	})
	require.NoError(t, err)
	defer server.Stop()
	defer func() { require.NoError(t, listener.Close()) }()
	client, err := NewExecutionRPCClient(t.Context(), Endpoint{Url: "gqrl.ipc"}, nil)
	require.NoError(t, err)
	defer client.Close()
	var result string
	require.NoError(t, client.CallContext(t.Context(), &result, "engine_hello"))
	require.Equal(t, "ok", result)
}

func TestExecutionHTTPClientForbidsRemotePlaintext(t *testing.T) {
	for _, client := range []*http.Client{Endpoint{}.HttpClient(), NewHttpClientWithSecret(strings.Repeat("x", 64))} {
		_, err := client.Get("http://engine.example:8551")
		require.ErrorContains(t, "requires post-quantum HTTPS", err)
	}
}

func TestExecutionRPCRejectsInvalidJWTSecret(t *testing.T) {
	for _, size := range []int{0, 32, 63, 65} {
		endpoint := HttpEndpoint("http://127.0.0.1:8551")
		endpoint.Auth = AuthorizationData{Method: authorization.Bearer, Value: strings.Repeat("x", size)}
		_, err := NewExecutionRPCClient(t.Context(), endpoint, nil)
		require.ErrorContains(t, "64 bytes", err)
	}
}

func TestExecutionRPCForbidsRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected request to redirect target")
	}))
	defer target.Close()
	source := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer source.Close()
	endpoint := HttpEndpoint(source.URL)
	endpoint.Auth = AuthorizationData{Method: authorization.Bearer, Value: strings.Repeat("x", 64)}
	client, err := NewExecutionRPCClient(t.Context(), endpoint, nil)
	require.NoError(t, err)
	defer client.Close()
	var result string
	if err := client.Call(&result, "qrl_chainId"); err == nil {
		t.Fatal("expected redirect to be rejected")
	}
}

func TestExecutionRPCTLS(t *testing.T) {
	key, err := mldsa.GenerateKey(mldsa.MLDSA87())
	require.NoError(t, err)
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, key.Public(), key)
	require.NoError(t, err)
	pqCert := []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}
	secret := bytes.Repeat([]byte{0x5a}, 64)
	for _, test := range []struct {
		name   string
		certs  []tls.Certificate
		curve  tls.CurveID
		trust  bool
		wantOK bool
	}{
		{"ML-DSA-87 and ML-KEM-1024", pqCert, tls.MLKEM1024, true, true},
		{"untrusted issuer", pqCert, tls.MLKEM1024, false, false},
		{"classical certificate", nil, tls.MLKEM1024, true, false},
		{"classical key exchange", pqCert, tls.X25519, true, false},
		{"hybrid key exchange", pqCert, tls.X25519MLKEM768, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !test.wantOK {
					t.Error("RPC reached an untrusted server")
					return
				}
				if r.TLS == nil || r.TLS.CurveID != tls.MLKEM1024 || r.TLS.Version != tls.VersionTLS13 {
					t.Error("wrong TLS configuration")
				}
				token, err := jwt.Parse(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), func(*jwt.Token) (any, error) {
					return secret, nil
				}, jwt.WithValidMethods([]string{"HS512"}))
				if err != nil || !token.Valid || r.Header.Get("X-Test") != "ok" {
					t.Error("missing or invalid Engine headers")
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
			}))
			server.TLS = &tls.Config{MinVersion: tls.VersionTLS13, CurvePreferences: []tls.CurveID{test.curve}, Certificates: test.certs}
			server.StartTLS()
			defer server.Close()
			endpoint := HttpEndpoint(server.URL)
			endpoint.TLSRoots = x509.NewCertPool()
			if test.trust {
				endpoint.TLSRoots.AddCert(server.Certificate())
			}
			endpoint.Auth = AuthorizationData{Method: authorization.Bearer, Value: string(secret)}
			client, err := NewExecutionRPCClient(t.Context(), endpoint, http.Header{"X-Test": {"ok"}})
			require.NoError(t, err)
			defer client.Close()
			var result string
			err = client.Call(&result, "qrl_chainId")
			if test.wantOK {
				require.NoError(t, err)
				require.Equal(t, "0x1", result)
			} else if err == nil {
				t.Fatal("expected TLS handshake to fail")
			}
		})
	}
}
