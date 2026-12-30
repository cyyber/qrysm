package execution

import (
	"crypto/x509"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/theQRL/qrysm/beacon-chain/execution"
	"github.com/theQRL/qrysm/cmd/beacon-chain/flags"
	"github.com/theQRL/qrysm/io/file"
	"github.com/theQRL/qrysm/network"
	"github.com/urfave/cli/v2"
)

// FlagOptions for execution service flag configurations.
func FlagOptions(c *cli.Context) ([]execution.Option, error) {
	endpoint, err := parseExecutionChainEndpoint(c)
	if err != nil {
		return nil, err
	}
	u, err := network.HttpEndpoint(endpoint).ExecutionURL()
	if err != nil {
		return nil, err
	}
	jwtSecret, err := parseJWTSecretFromFile(c)
	if err != nil {
		return nil, errors.Wrap(err, "could not read JWT secret file for authenticating execution API")
	}
	headers := strings.Split(c.String(flags.ExecutionEngineHeaders.Name), ",")
	opts := []execution.Option{
		execution.WithHttpEndpoint(endpoint),
		execution.WithExecutionHeaderRequestLimit(c.Uint64(flags.ExecutionHeaderReqLimit.Name)),
		execution.WithHeaders(headers),
	}
	if len(jwtSecret) > 0 {
		opts = append(opts, execution.WithHttpEndpointAndJWTSecret(endpoint, jwtSecret))
	}
	if ca := c.String(flags.ExecutionTLSCAFlag.Name); ca != "" {
		if u.Scheme != "https" {
			return nil, errors.New("--execution-tls-ca requires an HTTPS execution endpoint")
		}
		pem, err := file.ReadFileAsBytes(ca)
		if err != nil {
			return nil, errors.Wrap(err, "could not read execution TLS roots")
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("no certificates in execution TLS CA file")
		}
		opts = append(opts, execution.WithExecutionTLSRoots(roots))
	}
	return opts, nil
}

// parseJWTSecretFromFile reads the optional shared HS512 secret for gqrl.
func parseJWTSecretFromFile(c *cli.Context) ([]byte, error) {
	jwtSecretFile := c.String(flags.ExecutionJWTSecretFlag.Name)
	if jwtSecretFile == "" {
		return nil, nil
	}
	enc, err := file.ReadFileAsBytes(jwtSecretFile)
	if err != nil {
		return nil, err
	}
	secret, err := network.ParseJWTSecret(string(enc))
	if err != nil {
		return nil, err
	}
	log.Infof("Finished reading JWT secret from %s", jwtSecretFile)
	return secret, nil
}

func parseExecutionChainEndpoint(c *cli.Context) (string, error) {
	if c.String(flags.ExecutionEngineEndpoint.Name) == "" {
		// TODO(now.youtrack.cloud/issue/TQ-1)
		return "", fmt.Errorf(
			"you need to specify %s to provide a connection endpoint to a QRL execution client "+
				"for your Qrysm beacon node. This is a requirement for running a node. You can read more about "+
				"how to configure this execution client connection in our docs here "+
				"https://docs.prylabs.network/docs/install/install-with-script",
			flags.ExecutionEngineEndpoint.Name,
		)
	}
	return c.String(flags.ExecutionEngineEndpoint.Name), nil
}
