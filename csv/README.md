# csv
CSV read and write helpers with configurable separators and header utilities.

## Purpose
Use this package to read, iterate, and write CSV data with simple options-based APIs.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [Read / ReadWithOptions](read_test.go#L29) | Reads all CSV records, optionally with separator/options. |
| [ReadWithHeader](read_test.go#L12) | Returns header and remaining rows separately. |
| [ReadEach](read_test.go#L43) | Streams records to a callback function per row. |
| [Write / WriteFile](write_test.go#L11) | Writes CSV records to default or explicit file paths. |
| [WriteFileWithHeader](write_test.go#L25) | Writes header plus row data in one call. |
| [WriteFileWithOptions](write_test.go#L39) | Writes CSV records with writer options such as separator. |

## Links
- [Back to package table](../README.md#packages)
