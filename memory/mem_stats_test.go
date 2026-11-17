package memory_test

import (
	"testing"

	"github.com/derekpedersen/go-utils/memory"
)

func TestGetMemory(t *testing.T) {
	stats := memory.GetMemory()
	if stats.Sys == 0 {
		t.Fatal("expected runtime memory stats")
	}
}

func TestGetMemoryLogFields(t *testing.T) {
	fields := memory.GetMemoryLogFields()
	if len(fields) == 0 {
		t.Fatal("expected memory log fields")
	}
	if _, ok := fields["Mem Alloc MiB"]; !ok {
		t.Fatal("expected Mem Alloc MiB field")
	}
}
