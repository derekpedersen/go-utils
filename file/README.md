# file
File utilities for atomic writes, safe copies, line counting, and gzip extraction.

## Purpose
Use this package for common filesystem operations that need safer write/copy behavior and simple reader helpers.

## Main APIs
- OpenFile
- OpenCsvReader
- LineCounter
- Exists
- EnsureDir
- AtomicWrite
- CopyFile
- UnZipGzCsv / UnZipGzCsvTo

## Example
```go
err := file.AtomicWrite("./out/data.txt", []byte("hello"), 0644)
```

## Links
- [Back to package table](../README.md#packages)
