# aws
AWS utility helpers for session setup, S3 object downloads, and DynamoDB batch writes.

## Purpose
Use this package to initialize shared AWS clients and run common S3 and DynamoDB operations with minimal boilerplate.

## Main APIs
- InitSession(region, s3Bucket, s3BucketPrefixes)
- InitDynamoDb()
- Download / DownloadWithClient
- DownloadKey / DownloadKeyWithClient / DownloadKeyWithContext
- DynamoDbBatchWrite / DynamoDbBatchWriteWithClient

## Example
```go
utilsaws.InitSession("us-east-1", "", "")
err := utilsaws.Download("local.json", "my-bucket")
```

## Links
- [Back to package table](../README.md#packages)
