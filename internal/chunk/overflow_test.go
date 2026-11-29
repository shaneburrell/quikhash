package chunk

import (
	"bytes"
	"strings"
	"testing"
)

func TestNormalizeRejectsAvgSizeOverflow(t *testing.T) {
	avg := uint32(1 << 30)
	_, err := Options{AvgSize: avg, MinSize: 1024, MaxSize: 100}.Normalize()
	if err == nil {
		t.Fatal("expected overflow error when scaling max_size")
	}
	if !strings.Contains(err.Error(), "overflow") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChunkReaderRejectsAvgSizeOverflow(t *testing.T) {
	avg := uint32(1 << 30)
	_, err := ChunkReader(bytes.NewReader([]byte("x")), 1, Options{
		AvgSize: avg, MinSize: 1024, MaxSize: 100,
	})
	if err == nil {
		t.Fatal("expected error, not infinite loop")
	}
}

func TestValidateRejectsInvalidSizes(t *testing.T) {
	cases := []Options{
		{AvgSize: 4096, MinSize: 5000, MaxSize: 8192},
		{AvgSize: 4096, MinSize: 1024, MaxSize: 1000},
	}
	for i, o := range cases {
		if err := o.Validate(); err == nil {
			t.Fatalf("case %d: expected validate error", i)
		}
	}
}
