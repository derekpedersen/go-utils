package file_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/derekpedersen/go-utils/file"
)

func TestOpenFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "records.txt")
	if err := os.WriteFile(filename, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	f, err := file.OpenFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
}

func TestOpenCsvReader(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "records.psv")
	if err := os.WriteFile(filename, []byte("name|value\nAda|42\n"), 0644); err != nil {
		t.Fatal(err)
	}

	f, err := file.OpenFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	reader := file.OpenCsvReader(f)
	record, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(record) != 2 || record[0] != "name" || record[1] != "value" {
		t.Fatalf("unexpected header: %v", record)
	}
}

func TestLineCounter(t *testing.T) {
	count, err := file.LineCounter(strings.NewReader("a\nb\nc\n"))
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("got %d lines", count)
	}
}
