package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhaizhoux/tabknit/internal/tab"
)

func TestCLIDemoVersionHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, strings.NewReader(""), &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tabknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, strings.NewReader(""), &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tabknit bench") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"VERIFIED=true", "issues[25]{", "tabknit Packed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}
}

func TestCLIPackUnpackBenchFlow(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.json")
	packedPath := filepath.Join(dir, "packed.tab")
	restoredPath := filepath.Join(dir, "restored.json")
	if err := os.WriteFile(inPath, tab.DemoPayload(), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"pack", inPath, "--out", packedPath}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("pack failed: code=%d err=%q", code, errBuf.String())
	}
	out.Reset()
	if code := run([]string{"unpack", packedPath, "--pretty", "--out", restoredPath}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("unpack failed: code=%d err=%q", code, errBuf.String())
	}
	out.Reset()
	if code := run([]string{"bench", inPath, "--format", "json"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("bench json failed: code=%d err=%q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"round_trip_verified": true`) {
		t.Errorf("unexpected bench json:\n%s", out.String())
	}

	// Stdin pipe roundtrip
	out.Reset()
	if code := run([]string{"pack", "-"}, strings.NewReader(`[{"id":1,"name":"ok"}]`), &out, &errBuf); code != 0 {
		t.Fatalf("stdin pack failed: code=%d", code)
	}
	packedStr := out.String()
	out.Reset()
	if code := run([]string{"unpack", "-"}, strings.NewReader(packedStr), &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"name":"ok"`) {
		t.Fatalf("stdin unpack failed: code=%d out=%q", code, out.String())
	}

	if code := run(nil, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"unknown"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown cmd, got %d", code)
	}
}
