# Unencrypted Keys Generator

This development tool writes unencrypted ML-DSA-87 validator seeds to a JSON
file. Each `validator_key` contains a base64-encoded seed. Keep the file private
and use these keys only for testing.

The following command generates 64 deterministic validator keys.

```sh
bazel run //tools/unencrypted-keys-gen -- --num-keys 64 --output-json /path/to/output.json
```

Both arguments are required. Use `--start-index` to select the first
deterministic key or `--random` to generate random keys.
