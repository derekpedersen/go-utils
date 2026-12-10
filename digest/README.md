# digest
Cryptographic digest helpers for SHA-256 and SHA-512 across bytes, readers, and files.

## Purpose
Use this package to generate SHA digests for in-memory data, streams, and files.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [SHA256 / SHA512](digest_test.go#L12) | Computes digest strings from byte slices. |
| [SHA256Reader / SHA512Reader](digest_test.go#L20) | Computes digest strings from any io.Reader stream. |
| [SHA256File / SHA512File](digest_test.go#L31) | Computes digest strings directly from files. |

## Links
- [Back to package table](../README.md#packages)
