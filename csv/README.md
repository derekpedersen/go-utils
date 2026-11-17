# csv
CSV read and write helpers with configurable separators and header utilities.

## Purpose
Use this package to read, iterate, and write CSV data with simple options-based APIs.

## Main APIs
- Read / ReadWithOptions
- ReadWithHeader
- ReadEach
- Write / WriteFile
- WriteFileWithHeader
- WriteFileWithOptions

## Example
```go
records, err := csv.Read("records.csv", nil)
err = csv.WriteFile("out.csv", records)
```

## Links
- [Back to package table](../README.md#packages)
