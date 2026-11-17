# digest
Cryptographic digest helpers for SHA-256 and SHA-512 across bytes, readers, and files.

## Purpose
Use this package to generate SHA digests for in-memory data, streams, and files.

## Main APIs
- SHA256 / SHA512
- SHA256Reader / SHA512Reader
- SHA256File / SHA512File

## Example
```go
checksum := digest.SHA256([]byte("payload"))
```

## Links
- [Back to package table](../README.md#packages)
