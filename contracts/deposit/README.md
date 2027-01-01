# Validator Deposit Contract Local Copy

This package contains a copy of the official Ethereum [Validator Deposit Contract](https://github.com/ethereum/consensus-specs/tree/e4a9c5fa29def20c4264cd860868f131d6f40e72/solidity_deposit_contract) along with its ABI, bytecode, and Go bindings adapted from go-ethereum's `abigen` with selectors and event topics from go-qrl's `abigen`. It contains useful test harnesses for setting up and deploying a validator deposit contract using Go bindings, which are used across tests in Qrysm.

## QRL changes and regenerating `bytecode.bin`

`deposit_contract.hyp` is the QRL port (Hyperion, ML-DSA-87 keys, 64-byte
withdrawal recipients) and additionally carries the validator's 64-byte
`randao_commitment` (top layer of the RANDAO hash onion), both in the
`DepositEvent` and in the signed `DepositData` root. The root is computed by
the QRVM `depositroot` precompile (go-qrl `core/vm`, address `0x01`), called
directly via `staticcall` with the five fields concatenated; go-qrl's
precompile must hash the same five-field container.

Roots are 64 bytes. The beacon chain's SSZ tree hash is SHA3-512 with 64-byte
chunks, so the `DepositData` root that `depositroot` returns, the nodes of the
deposit tree and the deposit root are `bytes64` values. The contract hashes the
tree with Hyperion’s `sha3_512` builtin (QRVM opcode `0x22`). The `depositroot`
precompile must also use SHA3-512 to compute the leaf.

The contract enforces `MIN_DEPOSIT_AMOUNT` (`msg.value >= 2000 quanta`); keep it
in sync with `MinDepositAmount` in `config/params/mainnet_config.go`. Consensus
does not check the floor, so the contract is the only guard against cheap,
never-activated validator records.

`bytecode.bin` contains the creation bytecode compiled without optimization
using the Hyperion sources in `cyyber/hyperion@c2137e2b`. CBOR metadata is
omitted so build-specific version strings stay out of genesis. Use a matching
`hypc` build with the `SHA3_512` opcode at `0x22` and SHA3-512 ABI hashing.
The earlier Keccak-512 compiler emits different selectors and topics.

`bytecode.go` extracts the runtime code for genesis. The first four bytes of
SHA3-512 of the function signature form its selector, e.g. `0xe53eafec` for
`get_deposit_count()`. The first topic of each `DepositEvent` is the full
64-byte SHA3-512 digest matched by `beacon-chain/execution`. Regenerate from
the Qrysm repository root using the matching go-qrl `abigen`.

```sh
hypc --bin --abi --no-cbor-metadata -o out --overwrite contracts/deposit/deposit_contract.hyp
tr -d '\n' < out/DepositContract.bin > contracts/deposit/bytecode.bin
abigen --abi out/DepositContract.abi --pkg deposit --type DepositContract --out out/contract.go
# Check that the ABI matches abi.json and sync selector and topic changes to contract.go.
```

A genesis allocation does not run the constructor, so the storage it writes
(the zero hashes) is precomputed in `DefaultDepositContractStorage`
(`runtime/interop/genesis.go`). The test
`TestGqrlTestnetGenesis_DepositContractMatchesConstructor` in `runtime/interop`
compares that code and storage with a contract created by its constructor; run
it after regenerating. If it reports a storage difference, the constructor now
writes other slots or values: set `DefaultDepositContractStorage` to exactly the
non-zero 64-byte words the constructor leaves in storage, remove the slots it
no longer writes, and run the test again. For slots up to `lastSlot` (0x40) the
test prints the slot and both values. If only the storage roots differ, the
difference is in a slot above that range; raise `lastSlot` in the test until
the scan names it. `apps/el-gen/genesis_gqrl.py` in qrl-genesis-generator
embeds the same runtime code and storage and has to be updated together with
`bytecode.bin`.
