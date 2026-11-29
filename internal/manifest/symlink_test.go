package manifest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shaneburrell/quikhash/internal/chunk"
)

func TestWriteFileIgnoresPredictableTmpSymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(victim, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	manPath := filepath.Join(dir, "m.json")
	if err := os.Symlink(victim, manPath+".tmp"); err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: Version, Size: 0, Digest: "", Chunks: nil}
	if err := WriteFile(manPath, m); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "untouched" {
		t.Fatalf("predictable .tmp symlink clobbered victim: %q", got)
	}
	if _, err := os.Stat(manPath); err != nil {
		t.Fatal("manifest not written")
	}
}

func TestDumpIgnoresPredictableTmpSymlink(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.bin")
	data := []byte("symlink-safe-dump")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	opt := chunk.Options{AvgSize: 1 * 1024, MinSize: 256, MaxSize: 4 * 1024}
	m, err := HashFile(src, opt)
	if err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(victim, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(chunkDir, m.Chunks[0].Digest)
	if err := os.Symlink(victim, out+".tmp"); err != nil {
		t.Fatal(err)
	}
	if _, err := Dump(src, m, DumpOptions{OutDir: chunkDir, Workers: 1, Resume: false}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "untouched" {
		t.Fatalf("predictable .tmp symlink clobbered victim: %q", got)
	}
}

func TestReconstructIgnoresPredictableTmpSymlink(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.bin")
	data := []byte(strings.Repeat("reconstruct-safe\n", 50))
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	opt := chunk.Options{AvgSize: 512, MinSize: 128, MaxSize: 2 * 1024}
	m, err := HashFile(src, opt)
	if err != nil {
		t.Fatal(err)
	}
	chunkDir := filepath.Join(dir, "chunks")
	if _, err := Dump(src, m, DumpOptions{OutDir: chunkDir, Workers: 1}); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(victim, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "out.bin")
	if err := os.Symlink(victim, outPath+".quikhash.tmp"); err != nil {
		t.Fatal(err)
	}
	if err := Reconstruct(m, ReconstructOptions{ChunksDir: chunkDir, OutPath: outPath, Workers: 1}); err != nil {
		t.Fatal(err)
	}
	gotVictim, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotVictim) != "untouched" {
		t.Fatalf("predictable .quikhash.tmp symlink clobbered victim: %q", gotVictim)
	}
	gotOut, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotOut, data) {
		t.Fatal("reconstruct output mismatch")
	}
}
