# aws
AWS utility helpers for session setup, S3 object downloads, and DynamoDB batch writes.

## Purpose
Use this package to initialize shared AWS clients and run common S3 and DynamoDB operations with minimal boilerplate.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [InitSession(region, s3Bucket, s3BucketPrefixes)](aws_test.go#L78) | Initializes the shared AWS session used by package-level helpers. |
| [InitDynamoDb()](aws_test.go#L78) | Initializes the shared DynamoDB client from the current session. |
| [Download / DownloadWithClient](aws_test.go#L32) | Downloads an S3 object to a local file path. |
| [DownloadKey / DownloadKeyWithClient / DownloadKeyWithContext](aws_test.go#L54) | Downloads a specific S3 object key to a local path, optionally with context or injected client. |
| [DynamoDbBatchWrite / DynamoDbBatchWriteWithClient](aws_test.go#L89) | Performs DynamoDB batch writes and returns the AWS SDK output/error. |

## Links
- [Back to package table](../README.md#packages)
