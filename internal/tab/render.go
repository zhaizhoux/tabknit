package tab

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatBenchTable renders a crisp side-by-side token compression benchmark.
func FormatBenchTable(r *BenchReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "tabknit — Lossless Tabular JSON-to-LLM Token Compressor\n")
	fmt.Fprintf(&b, "============================================================\n")
	fmt.Fprintf(&b, "Input             : %s\n", r.Source)
	fmt.Fprintf(&b, "Round-Trip Check  : VERIFIED=%v (100%% lossless JSON equality)\n\n", r.RoundTripVerified)
	fmt.Fprintf(&b, "  Format          Bytes     Est. Tokens   Savings vs Pretty\n")
	fmt.Fprintf(&b, "  ---------------------------------------------------------\n")
	fmt.Fprintf(&b, "  Pretty JSON     %-9d %-13d 0.0%%\n", r.PrettyBytes, r.PrettyTokens)
	minSave := 0.0
	if r.PrettyTokens > 0 {
		minSave = float64(r.PrettyTokens-r.MinifiedTokens) * 100.0 / float64(r.PrettyTokens)
	}
	fmt.Fprintf(&b, "  Minified JSON   %-9d %-13d %.1f%%\n", r.MinifiedBytes, r.MinifiedTokens, minSave)
	fmt.Fprintf(&b, "  tabknit Packed  %-9d %-13d %.1f%% (%.1f%% vs minified)\n",
		r.PackedBytes, r.PackedTokens, r.SavedVsPrettyPct, r.SavedVsMinPct)
	fmt.Fprintf(&b, "\nEstimated Input Cost Saved : $%.2f per 10,000 calls (vs minified @ $2.50/1M tok)\n", r.USDPer10kSaved)
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
