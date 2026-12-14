package netlink

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanTraceMatchesSharedTraceID(t *testing.T) {
	dir := t.TempDir()
	lines := `{"trace":"0xabc","event":"netlink.hop.start"}
{"trace":"0xdef","event":"other"}
{"trace":"0xabc","event":"queue.enqueue"}
`
	if err := os.WriteFile(filepath.Join(dir, "a.ndjson"), []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ScanTrace(dir, "2748") // 0xabc in decimal
	if err != nil {
		t.Fatal(err)
	}
	if got.Events != 2 || got.Files != 1 {
		t.Fatalf("summary = %+v", got)
	}
	if len(got.Names) != 2 || got.Names[0] != "netlink.hop.start" || got.Names[1] != "queue.enqueue" {
		t.Fatalf("names = %v", got.Names)
	}
	if _, err := ScanTrace(dir, "0x123"); err != nil {
		t.Fatal(err)
	}
	if _, err := ScanTrace(dir, ""); err == nil {
		t.Fatal("empty trace id accepted")
	}
}
