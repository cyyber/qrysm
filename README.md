# Qrysm: A QRL Consensus Implementation Written in Go

[![Discord](https://user-images.githubusercontent.com/7288322/34471967-1df7808a-efbb-11e7-9088-ed0b04151291.png)](https://www.theqrl.org/discord)

This is the core repository for Qrysm, a [Golang](https://golang.org/) implementation of the QRL Consensus specification, developed by [The QRL](https://theqrl.org) and based on the [Prysmatic Labs implementation](https://github.com/prysmaticlabs/prysm) of the Eth2 consensus specification. See the [Changelog](https://github.com/theQRL/qrysm/releases) for details of the latest releases and upcoming breaking changes.

### Getting Started

A set of installation and usage instructions are available in the [documentation portal](https://test-qrl.theqrl.org). If you still have questions, feel free to stop by our [Discord](https://www.theqrl.org/discord).

### Connecting the beacon node to gqrl

Build with Go 1.27.5 or newer using Bazel or `hack/go-patched.sh`. The beacon
node defaults to gqrl's local IPC endpoint (`~/.qrl/execution/gqrl.ipc` on
Linux). For a custom data directory, testnet or betanet, pass
`--execution-endpoint=/path/to/gqrl.ipc`. Only trusted processes should
have access to this socket. It exposes all registered RPC modules and uses
OS permissions for access control. IPC requires no JWT.

If you previously used the default HTTP connection, select it explicitly
with `--execution-endpoint=http://127.0.0.1:8551 --jwt-secret=/path/to/jwt.hex`.
The beacon node permits unencrypted HTTP only on loopback. It refuses redirects.

For a remote execution client, configure its authenticated HTTPS listener first,
then run the beacon node with the following options.

```sh
--execution-endpoint=https://engine.example.org:8551 \
--execution-tls-ca=/path/to/engine-ca.pem \
--jwt-secret=/path/to/jwt.hex
```

The HTTPS endpoint must support TLS 1.3 with standalone ML-KEM-1024 and a
verified ML-DSA-87 certificate chain, including the trust anchor. The certificate
must cover the specified host. The optional PEM file replaces system trust
roots for this connection. Qrysm uses Go's TLS 1.3 cipher suite negotiation.

The testnet genesis command, deposit submission CLI and execution balance
exporter also accept IPC, loopback HTTP or post-quantum HTTPS for execution
RPC. For HTTPS, install the ML-DSA-87 root in the system trust store.

## License

[GNU General Public License v3.0](https://www.gnu.org/licenses/gpl-3.0.en.html)

## Legal Disclaimer

[Terms of Use](/TERMS_OF_SERVICE.md)
