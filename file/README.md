# file
File utilities for atomic writes, safe copies, line counting, and gzip extraction.

## Purpose
Use this package for common filesystem operations that need safer write/copy behavior and simple reader helpers.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [OpenFile](reader_test.go#L12) | Opens a file and returns the file handle. |
| [OpenCsvReader](reader_test.go#L25) | Creates a CSV reader configured for package defaults. |
| [LineCounter](reader_test.go#L47) | Counts newline-delimited records from any reader. |
| [Exists](write_test.go#L44) | Checks file existence without treating missing files as errors. |
| [EnsureDir](write_test.go#L66) | Creates directories recursively when needed. |
| [AtomicWrite](write_test.go#L11) | Writes file contents atomically through a temporary file + rename. |
| [CopyFile](write_test.go#L25) | Copies file contents and syncs the destination. |
| [UnZipGzCsv / UnZipGzCsvTo](unzip_test.go#L12) | Expands gzip-compressed CSV files to output paths. |

## Links
- [Back to package table](../README.md#packages)
