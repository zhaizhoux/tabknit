package tab

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestPackUnpackLosslessEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{
			name: "root-uniform-array-with-special-types",
			raw: `[
				{"id":1,"name":"Alice","num_str":"42","bool_str":"true","null_str":"null","tilde":"~","empty":"","note":"hello, world","active":true,"meta":null,"tags":["a","b"]},
				{"id":2,"name":"Bob \"B\"","num_str":"0","bool_str":"false","null_str":"ok","tilde":"plain","empty":" ","note":"line1\nline2","active":false,"meta":{"k":1,"v":"x,y"},"tags":[]}
			]`,
		},
		{
			name: "sparse-keys-and-top-level-object",
			raw: `{
				"service": "billing",
				"version": 3,
				"enabled": true,
				"rows": [
					{"id": 10, "host": "web-1", "cpu": 0.42},
					{"id": 11, "host": "web-2", "extra": "canary"}
				]
			}`,
		},
		{
			name: "demo-25-github-issues",
			raw:  string(DemoPayload()),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			packed, err := Pack([]byte(tc.raw))
			if err != nil {
				t.Fatalf("Pack failed: %v", err)
			}
			restored, err := Unpack(packed)
			if err != nil {
				t.Fatalf("Unpack failed: %v\npacked:\n%s", err, packed)
			}
			var want, got any
			if err := json.Unmarshal([]byte(tc.raw), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(restored, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("round-trip mismatch\nwant=%#v\ngot =%#v\npacked:\n%s", want, got, packed)
			}
		})
	}
}

func TestBenchmarkDemoSavesSignificantTokens(t *testing.T) {
	rep, packed, err := Benchmark("demo/issues.json", DemoPayload())
	if err != nil {
		t.Fatalf("Benchmark failed: %v", err)
	}
	if !rep.RoundTripVerified {
		t.Error("expected RoundTripVerified=true")
	}
	if rep.SavedVsPrettyPct < 45 || rep.SavedVsMinPct < 30 {
		t.Errorf("expected strong token savings, got pretty=%.1f%% min=%.1f%%", rep.SavedVsPrettyPct, rep.SavedVsMinPct)
	}
	if !strings.Contains(packed, "issues[25]{") {
		t.Errorf("expected issues[25] header in packed output:\n%s", packed)
	}
	tbl := FormatBenchTable(rep)
	if !strings.Contains(tbl, "VERIFIED=true") || !strings.Contains(tbl, "tabknit Packed") {
		t.Errorf("unexpected table:\n%s", tbl)
	}
	js, err := FormatJSON(rep)
	if err != nil || !strings.Contains(string(js), `"round_trip_verified": true`) {
		t.Errorf("unexpected JSON: err=%v body=%s", err, string(js))
	}
}

func TestErrorPaths(t *testing.T) {
	if _, err := Pack([]byte("{broken")); err == nil {
		t.Error("expected invalid json error")
	}
	if _, err := Unpack(""); err == nil {
		t.Error("expected empty packed error")
	}
	if _, err := Unpack("[2]{a,b}:\n1,2\n"); err == nil {
		t.Error("expected truncated table row error")
	}
	if _, err := Unpack("[1]{a,b}:\n1,2,3\n"); err == nil {
		t.Error("expected column count mismatch error")
	}
}
