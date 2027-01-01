# Third Party Package Patching

This directory includes local patches to third party dependencies we use in Qrysm. Sometimes,
we need to make a small change to some dependency for ease of use in Qrysm without wanting
to maintain our own fork of the dependency ourselves. Our build tool, [Bazel](https://bazel.build)
allows us to include patches in a seamless manner based on simple diff rules.

This README outlines how patching works in Qrysm and an explanation of previously
created patches. 

**Given maintaining a patch can be difficult and tedious,
patches are NOT the recommended way of modifying dependencies in Qrysm 
unless really needed**

## Table of Contents

- [Prerequisites](#prerequisites)
- [Creating a Patch](#creating-a-patch)
- [Configuring Bazel](#configuring-bazel)
- [Patches and the go command](#patches-and-the-go-command)
- [Peer ID patches](#peer-id-patches)
- [GossipSub cache patch](#gossipsub-cache-patch)

## Prerequisites

**Bazel Installation:**
  - The latest release of [Bazel](https://docs.bazel.build/versions/master/install.html)
  - A modern UNIX operating system (MacOS included)

## Creating a Patch

To create a patch, we need an original version of a dependency which we will refer to as `a`
and the patched version referred to as `b`. 

```
cd /tmp
git clone https://github.com/someteam/somerepo a
git clone https://github.com/someteam/somerepo b && cd b
```
Then, make all your changes in `b` and finally create the diff of all your changes as follows:
```
cd ..
diff -ur --exclude=".git" a b > $GOPATH/src/github.com/theQRL/qrysm/third_party/YOURPATCH.patch
```

## Configuring Bazel

Next, tell Bazel about the patch by updating the dependency definition in `MODULE.bazel`.
Here's an example using a `go_deps.module_override`:

```
go_deps.module_override(
    patch_strip = 1,
    patches = ["//third_party:com_github_grpc_ecosystem_grpc_gateway_v2-googleapis.patch"],
    path = "github.com/grpc-ecosystem/grpc-gateway/v2",
)
```

Now, when used in Qrysm, the dependency you patched will have the patched modifications
when you run your code.

## Patches and the go command

Bazel is the only build tool that applies these patches by itself. The go command has no way to
patch a dependency: `go build` and `go test` use the modules as they were published. For most of
the patches this makes no difference to a program built with the go command, since they only
concern the Bazel build or code generation.

The [peer ID patches](#peer-id-patches) and [GossipSub cache patch](#gossipsub-cache-patch)
also apply to Go builds. `hack/go-patched.sh` copies the relevant modules from the module
cache, patches the copies, and runs Go with a temporary module file that points to them.

```
hack/go-patched.sh build -o /tmp/beacon-chain ./cmd/beacon-chain
hack/go-patched.sh test ./beacon-chain/p2p/...
```

A patch that the go command needs as well has to be listed in that script, next to its
`go_deps.module_override` in `MODULE.bazel`.

## Peer ID patches

- `com_github_libp2p_go_libp2p-peer-id-sha3-512.patch`
- `com_github_multiformats_go_multiaddr-peer-id-sha3-512.patch`

Qrysm derives a Falcon node's peer ID from the SHA3-512 hash of its protobuf-encoded
public key. The patches let go-libp2p and go-multiaddr read this multihash (code
`0x14`, digest length `0x40`). Its base58 encoding has 90 characters and begins with
`8t`. The parsers retain support for standard SHA-256 and inline IDs. Refresh static
peer addresses when switching to this network. The same key now has a different ID.
The matching transport protocol is `/qrl/pqsec/2`.

Both patches have to be applied or neither. A program with only one of them, or with none, would
derive other peer IDs than the rest of the network and could not connect to it, so a beacon node
checks at start that it was built with both and does not start otherwise
(`libp2pkey.CheckPeerIDs` in `crypto/libp2pkey`).

When go-libp2p or go-multiaddr is updated, check that the patches still apply:

```
patch --dry-run -p1 -d "$(go list -m -f '{{.Dir}}' github.com/libp2p/go-libp2p)" < third_party/com_github_libp2p_go_libp2p-peer-id-sha3-512.patch
patch --dry-run -p1 -d "$(go list -m -f '{{.Dir}}' github.com/multiformats/go-multiaddr)" < third_party/com_github_multiformats_go_multiaddr-peer-id-sha3-512.patch
```

## GossipSub cache patch

- `com_github_libp2p_go_libp2p_pubsub-idontwant-sha3-512.patch`

The `IDONTWANT` cache stores Qrysm's 64-byte message IDs directly. It keeps the length
for literal IDs and reserves length zero for SHA3-512 digests of empty or oversized
inputs. This changes only local cache keys. Peers exchange the same message IDs.

When updating go-libp2p-pubsub, check that the patch applies exactly and run the
cache tests. `-mod=mod` resolves the upstream test dependencies in the wrapper's
copy of `go.mod`.

```
patch --dry-run -F0 -p1 -d "$(go list -m -f '{{.Dir}}' github.com/libp2p/go-libp2p-pubsub)" < third_party/com_github_libp2p_go_libp2p_pubsub-idontwant-sha3-512.patch
hack/go-patched.sh test -mod=mod -run '(?i)idontwant' github.com/libp2p/go-libp2p-pubsub
```
