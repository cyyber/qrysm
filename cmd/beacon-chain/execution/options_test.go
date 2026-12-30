package execution

import (
	"bytes"
	"flag"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theQRL/qrysm/cmd/beacon-chain/flags"
	"github.com/theQRL/qrysm/io/file"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/urfave/cli/v2"
)

func TestExecutionChainCmd(t *testing.T) {
	app := cli.App{}
	set := flag.NewFlagSet("test", 0)
	set.String(flags.ExecutionEngineEndpoint.Name, "primary", "")
	ctx := cli.NewContext(&app, set, nil)

	endpoints, err := parseExecutionChainEndpoint(ctx)
	require.NoError(t, err)
	assert.Equal(t, "primary", endpoints)
}

func Test_parseJWTSecretFromFile(t *testing.T) {
	t.Run("no flag value specified leads to nil secret", func(t *testing.T) {
		app := cli.App{}
		set := flag.NewFlagSet("test", 0)
		set.String(flags.ExecutionJWTSecretFlag.Name, "", "")
		ctx := cli.NewContext(&app, set, nil)
		secret, err := parseJWTSecretFromFile(ctx)
		require.NoError(t, err)
		require.Equal(t, true, secret == nil)
	})
	t.Run("flag specified but no file found", func(t *testing.T) {
		app := cli.App{}
		set := flag.NewFlagSet("test", 0)
		set.String(flags.ExecutionJWTSecretFlag.Name, "/tmp/askdjkajsd", "")
		ctx := cli.NewContext(&app, set, nil)
		_, err := parseJWTSecretFromFile(ctx)
		require.ErrorContains(t, "no such file", err)
	})
	t.Run("empty string in file", func(t *testing.T) {
		app := cli.App{}
		set := flag.NewFlagSet("test", 0)
		fullPath := filepath.Join(t.TempDir(), "foohex")
		require.NoError(t, file.WriteFile(fullPath, []byte{}))
		set.String(flags.ExecutionJWTSecretFlag.Name, fullPath, "")
		ctx := cli.NewContext(&app, set, nil)
		_, err := parseJWTSecretFromFile(ctx)
		require.ErrorContains(t, "cannot be empty", err)
	})
	for _, tt := range []struct {
		name    string
		data    string
		wantErr string
	}{
		{"old 32-byte key", strings.Repeat("aa", 32), "128 hexadecimal digits"},
		{"short key", strings.Repeat("aa", 63), "128 hexadecimal digits"},
		{"long key", strings.Repeat("aa", 65), "128 hexadecimal digits"},
		{"odd length", strings.Repeat("a", 127), "128 hexadecimal digits"},
		{"invalid digit", strings.Repeat("a", 127) + "z", "invalid hexadecimal digits"},
		{"trailing data", strings.Repeat("aa", 64) + "zz", "128 hexadecimal digits"},
		{"bare", strings.Repeat("ab", 64), ""},
		{"prefixed", "0x" + strings.Repeat("ab", 64), ""},
		{"uppercase and whitespace", " \t0X" + strings.Repeat("AB", 64) + "\r\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fullPath := filepath.Join(t.TempDir(), "jwt.hex")
			require.NoError(t, file.WriteFile(fullPath, []byte(tt.data)))
			set := flag.NewFlagSet("test", 0)
			set.String(flags.ExecutionJWTSecretFlag.Name, fullPath, "")
			got, err := parseJWTSecretFromFile(cli.NewContext(&cli.App{}, set, nil))
			if tt.wantErr != "" {
				require.ErrorContains(t, tt.wantErr, err)
				if got != nil {
					t.Fatal("returned a partial secret")
				}
				return
			}
			require.NoError(t, err)
			require.DeepEqual(t, bytes.Repeat([]byte{0xab}, 64), got)
		})
	}
}

func TestExecutionChainPreregistration_EmptyWeb3Provider(t *testing.T) {
	app := cli.App{}
	set := flag.NewFlagSet("test", 0)
	set.String(flags.ExecutionEngineEndpoint.Name, "", "")
	ctx := cli.NewContext(&app, set, nil)
	_, err := parseExecutionChainEndpoint(ctx)
	assert.ErrorContains(t, "you need to specify", err)
}

func TestExecutionTransportFlags(t *testing.T) {
	if !strings.HasSuffix(flags.ExecutionEngineEndpoint.Value, "gqrl.ipc") {
		t.Fatalf("expected the gqrl IPC path by default, got %q", flags.ExecutionEngineEndpoint.Value)
	}
	badCA := filepath.Join(t.TempDir(), "bad.pem")
	require.NoError(t, file.WriteFile(badCA, []byte("not a certificate")))
	for _, tt := range []struct{ endpoint, ca, wantErr string }{
		{flags.ExecutionEngineEndpoint.Value, "", ""},
		{"http://127.0.0.1:8551", "", ""},
		{"http://engine.example:8551", "", "requires post-quantum HTTPS"},
		{"http://127.0.0.1:8551", badCA, "requires an HTTPS"},
		{"https://engine.example:8551", badCA, "no certificates"},
	} {
		set := flag.NewFlagSet("test", 0)
		set.String(flags.ExecutionEngineEndpoint.Name, tt.endpoint, "")
		set.String(flags.ExecutionTLSCAFlag.Name, tt.ca, "")
		_, err := FlagOptions(cli.NewContext(&cli.App{}, set, nil))
		if tt.wantErr != "" {
			require.ErrorContains(t, tt.wantErr, err)
		} else {
			require.NoError(t, err)
		}
	}
}
