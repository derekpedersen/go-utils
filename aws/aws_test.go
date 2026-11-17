package aws_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"
	utilsaws "github.com/derekpedersen/go-utils/aws"
	"github.com/google/uuid"
)

type fakeS3 struct {
	s3iface.S3API
	body io.ReadCloser
	err  error
}

func (client fakeS3) GetObject(input *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
	if client.err != nil {
		return nil, client.err
	}
	return &s3.GetObjectOutput{Body: client.body}, nil
}

func TestDownloadWithClient(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "download.txt")
	err := utilsaws.DownloadWithClient(filename, "bucket", fakeS3{body: io.NopCloser(bytes.NewBufferString("payload"))})
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "payload" {
		t.Fatalf("got %q", contents)
	}
}

func TestDownloadWithClientRejectsNilClient(t *testing.T) {
	err := utilsaws.DownloadWithClient(filepath.Join(t.TempDir(), "download.txt"), "bucket", nil)
	if err == nil {
		t.Fatal("expected nil client error")
	}
}

func TestDownloadKeyWithClient(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "nested", "download.txt")
	err := utilsaws.DownloadKeyWithClient(filename, "remote/key.json", "bucket", fakeS3{body: io.NopCloser(bytes.NewBufferString("payload"))})
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "payload" {
		t.Fatalf("got %q", contents)
	}
}

func TestDownloadKeyWithContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := utilsaws.DownloadKeyWithContext(ctx, filepath.Join(t.TempDir(), "download.txt"), "remote/key.json", "bucket", fakeS3{body: io.NopCloser(bytes.NewBufferString("payload"))})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestInitSessionAndInitDynamoDb(t *testing.T) {
	utilsaws.InitSession("us-east-1", "", "")
	if utilsaws.AWS_SESSION == nil {
		t.Fatal("expected AWS session to be initialized")
	}
	utilsaws.InitDynamoDb()
	if utilsaws.DYNAMO_DB == nil {
		t.Fatal("expected DynamoDB client to be initialized")
	}
}

func TestDynamoDbBatchWriteWithClientRejectsNilClient(t *testing.T) {
	_, err := utilsaws.DynamoDbBatchWriteWithClient(nil, &dynamodb.BatchWriteItemInput{}, uuid.New())
	if !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("got %v", err)
	}
}
