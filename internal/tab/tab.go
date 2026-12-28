package tab

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// BenchReport compares Pretty JSON, Minified JSON, and tabknit tabular wire formats.
type BenchReport struct {
	Source            string  `json:"source"`
	PrettyBytes       int     `json:"pretty_bytes"`
	PrettyTokens      int     `json:"pretty_tokens"`
	MinifiedBytes     int     `json:"minified_bytes"`
	MinifiedTokens    int     `json:"minified_tokens"`
	PackedBytes       int     `json:"packed_bytes"`
	PackedTokens      int     `json:"packed_tokens"`
	SavedVsPrettyPct  float64 `json:"saved_vs_pretty_pct"`
	SavedVsMinPct     float64 `json:"saved_vs_minified_pct"`
	USDPer10kSaved    float64 `json:"usd_per_10k_calls_saved"` // at $2.50 / 1M input tokens vs minified JSON
	RoundTripVerified bool    `json:"round_trip_verified"`
}

var (
	reTableRoot  = regexp.MustCompile(`^\[(\d+)\]\{([^}]*)\}:$`)
	reTableNamed = regexp.MustCompile(`^([A-Za-z0-9_.-]+)\[(\d+)\]\{([^}]*)\}:$`)
	reNumberLike = regexp.MustCompile(`^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$`)
)

// EstimateTokens provides a fast deterministic token estimate (chars / 4, min 1).
func EstimateTokens(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	return (n + 3) / 4
}

// Pack converts a JSON document into compact, LLM-friendly tabular notation and verifies lossless round-trip equality.
func Pack(rawJSON []byte) (string, error) {
	var v any
	if err := json.Unmarshal(rawJSON, &v); err != nil {
		return "", fmt.Errorf("invalid input json: %w", err)
	}
	packed, err := encodeRoot(v)
	if err != nil {
		return "", err
	}
	restored, err := Unpack(packed)
	if err != nil {
		return "", fmt.Errorf("round-trip decode failed: %w", err)
	}
	var want, got any
	_ = json.Unmarshal(rawJSON, &want)
	_ = json.Unmarshal(restored, &got)
	if !reflect.DeepEqual(want, got) {
		return "", fmt.Errorf("lossless round-trip verification failed")
	}
	return packed, nil
}

func encodeRoot(v any) (string, error) {
	switch x := v.(type) {
	case []any:
		if cols, ok := tabularColumns(x); ok {
			return writeTable("", x, cols), nil
		}
		b, err := json.Marshal(x)
		return string(b) + "\n", err
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		for _, k := range keys {
			val := x[k]
			if arr, ok := val.([]any); ok {
				if cols, tabOK := tabularColumns(arr); tabOK && isSimpleKey(k) {
					b.WriteString(writeTable(k, arr, cols))
					continue
				}
			}
			encKey := k
			if !isSimpleKey(k) {
				kb, _ := json.Marshal(k)
				encKey = string(kb)
			}
			b.WriteString(encKey)
			b.WriteString(": ")
			b.WriteString(encodeCell(val, true))
			b.WriteByte('\n')
		}
		return b.String(), nil
	default:
		b, err := json.Marshal(v)
		return string(b) + "\n", err
	}
}

func isSimpleKey(k string) bool {
	if k == "" {
		return false
	}
	for _, r := range k {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	return true
}

func tabularColumns(arr []any) ([]string, bool) {
	if len(arr) < 1 {
		return nil, false
	}
	colSet := make(map[string]bool)
	for _, elem := range arr {
		m, ok := elem.(map[string]any)
		if !ok {
			return nil, false
		}
		for k := range m {
			if !isSimpleKey(k) {
				return nil, false
			}
			colSet[k] = true
		}
	}
	if len(colSet) == 0 {
		return nil, false
	}
	cols := make([]string, 0, len(colSet))
	for k := range colSet {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	return cols, true
}

func writeTable(name string, rows []any, cols []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s[%d]{%s}:\n", name, len(rows), strings.Join(cols, ","))
	for _, r := range rows {
		m := r.(map[string]any)
		for ci, col := range cols {
			if ci > 0 {
				b.WriteByte(',')
			}
			val, exists := m[col]
			if !exists {
				b.WriteByte('~') // sentinel for absent key
				continue
			}
			b.WriteString(encodeCell(val, false))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func encodeCell(v any, allowComma bool) string {
	if v == nil {
		return "null"
	}
	switch x := v.(type) {
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		if needsQuotes(x, allowComma) {
			b, _ := json.Marshal(x)
			return string(b)
		}
		return x
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func needsQuotes(s string, allowComma bool) bool {
	if s == "" || s == "null" || s == "true" || s == "false" || s == "~" {
		return true
	}
	if reNumberLike.MatchString(s) {
		return true
	}
	if strings.TrimSpace(s) != s {
		return true
	}
	if s[0] == '"' || s[0] == '{' || s[0] == '[' {
		return true
	}
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' || r == '"' || r == '\\' {
			return true
		}
		if !allowComma && r == ',' {
			return true
		}
	}
	return false
}

// Unpack losslessly decodes tabknit tabular notation back into canonical JSON bytes.
func Unpack(packed string) ([]byte, error) {
	trimmed := strings.TrimSpace(packed)
	if trimmed == "" {
		return nil, fmt.Errorf("empty packed input")
	}
	// Pass-through raw JSON if root wasn't tabularized
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") && !strings.Contains(strings.SplitN(trimmed, "\n", 2)[0], "]{") {
		var tmp any
		if err := json.Unmarshal([]byte(trimmed), &tmp); err == nil {
			return json.Marshal(tmp)
		}
	}

	lines := strings.Split(strings.ReplaceAll(trimmed, "\r\n", "\n"), "\n")

	// Case 1: Root tabular array `[N]{col1,col2}:`
	if m := reTableRoot.FindStringSubmatch(lines[0]); len(m) == 3 {
		count, _ := strconv.Atoi(m[1])
		cols := strings.Split(m[2], ",")
		rows, nextIdx, err := parseTableRows(lines, 1, count, cols)
		if err != nil {
			return nil, err
		}
		if nextIdx != len(lines) {
			return nil, fmt.Errorf("unexpected trailing lines after root table at line %d", nextIdx+1)
		}
		return json.Marshal(rows)
	}

	// Case 2: Root object with key: value lines and named tables `key[N]{cols}:`
	obj := make(map[string]any)
	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		if m := reTableNamed.FindStringSubmatch(line); len(m) == 4 {
			key := m[1]
			count, _ := strconv.Atoi(m[2])
			cols := strings.Split(m[3], ",")
			rows, nextIdx, err := parseTableRows(lines, i+1, count, cols)
			if err != nil {
				return nil, fmt.Errorf("table %q: %w", key, err)
			}
			obj[key] = rows
			i = nextIdx
			continue
		}
		colonIdx := findKeyColon(line)
		if colonIdx < 0 {
			return nil, fmt.Errorf("line %d: malformed entry %q", i+1, line)
		}
		rawKey := strings.TrimSpace(line[:colonIdx])
		rawVal := strings.TrimSpace(line[colonIdx+1:])
		key := rawKey
		if strings.HasPrefix(rawKey, `"`) {
			if err := json.Unmarshal([]byte(rawKey), &key); err != nil {
				return nil, fmt.Errorf("line %d: invalid quoted key: %w", i+1, err)
			}
		}
		val, _, err := decodeCell(rawVal)
		if err != nil {
			return nil, fmt.Errorf("line %d key %q: %w", i+1, key, err)
		}
		obj[key] = val
		i++
	}
	return json.Marshal(obj)
}

func findKeyColon(line string) int {
	inStr := false
	esc := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if esc {
			esc = false
			continue
		}
		if c == '\\' && inStr {
			esc = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			continue
		}
		if c == ':' && !inStr {
			return i
		}
	}
	return -1
}

func parseTableRows(lines []string, start, count int, cols []string) ([]map[string]any, int, error) {
	if start+count > len(lines) {
		return nil, start, fmt.Errorf("expected %d rows, only %d remaining", count, len(lines)-start)
	}
	rows := make([]map[string]any, 0, count)
	for r := 0; r < count; r++ {
		rawRow := lines[start+r]
		cells, err := splitCells(rawRow)
		if err != nil {
			return nil, start + r, fmt.Errorf("row %d: %w", r+1, err)
		}
		if len(cells) != len(cols) {
			return nil, start + r, fmt.Errorf("row %d: expected %d columns, got %d", r+1, len(cols), len(cells))
		}
		item := make(map[string]any, len(cols))
		for ci, col := range cols {
			val, absent, err := decodeCell(cells[ci])
			if err != nil {
				return nil, start + r, fmt.Errorf("row %d col %q: %w", r+1, col, err)
			}
			if absent {
				continue
			}
			item[col] = val
		}
		rows = append(rows, item)
	}
	return rows, start + count, nil
}

func splitCells(row string) ([]string, error) {
	var cells []string
	var cur strings.Builder
	inStr := false
	esc := false
	depth := 0
	for i := 0; i < len(row); i++ {
		c := row[i]
		if esc {
			cur.WriteByte(c)
			esc = false
			continue
		}
		if c == '\\' && inStr {
			cur.WriteByte(c)
			esc = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			cur.WriteByte(c)
			continue
		}
		if !inStr {
			if c == '{' || c == '[' {
				depth++
			} else if c == '}' || c == ']' {
				depth--
			} else if c == ',' && depth == 0 {
				cells = append(cells, cur.String())
				cur.Reset()
				continue
			}
		}
		cur.WriteByte(c)
	}
	if inStr || depth != 0 {
		return nil, fmt.Errorf("unbalanced quotes or brackets in row")
	}
	cells = append(cells, cur.String())
	return cells, nil
}

func decodeCell(cell string) (any, bool, error) {
	if cell == "~" {
		return nil, true, nil
	}
	if cell == "null" {
		return nil, false, nil
	}
	if cell == "true" {
		return true, false, nil
	}
	if cell == "false" {
		return false, false, nil
	}
	if strings.HasPrefix(cell, `"`) || strings.HasPrefix(cell, "{") || strings.HasPrefix(cell, "[") {
		var v any
		if err := json.Unmarshal([]byte(cell), &v); err != nil {
			return nil, false, err
		}
		return v, false, nil
	}
	if reNumberLike.MatchString(cell) {
		f, err := strconv.ParseFloat(cell, 64)
		if err == nil {
			return f, false, nil
		}
	}
	return cell, false, nil
}

// Benchmark compares Pretty JSON, Minified JSON, and tabknit tabular wire formats.
func Benchmark(source string, rawJSON []byte) (*BenchReport, string, error) {
	var v any
	if err := json.Unmarshal(rawJSON, &v); err != nil {
		return nil, "", fmt.Errorf("parse %s: %w", source, err)
	}
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, "", err
	}
	var minBuf bytes.Buffer
	if err := json.Compact(&minBuf, pretty); err != nil {
		return nil, "", err
	}
	packed, err := Pack(rawJSON)
	if err != nil {
		return nil, "", err
	}

	pTok := EstimateTokens(string(pretty))
	mTok := EstimateTokens(minBuf.String())
	tTok := EstimateTokens(packed)

	savedPretty := 0.0
	if pTok > 0 {
		savedPretty = float64(pTok-tTok) * 100.0 / float64(pTok)
	}
	savedMin := 0.0
	if mTok > 0 {
		savedMin = float64(mTok-tTok) * 100.0 / float64(mTok)
	}
	// Savings per 10,000 LLM calls at $2.50 / 1M input tokens vs minified JSON
	savedTokensPer10k := float64(mTok-tTok) * 10000.0
	usdSaved := (savedTokensPer10k / 1_000_000.0) * 2.50
	if usdSaved < 0 {
		usdSaved = 0
	}

	return &BenchReport{
		Source:            source,
		PrettyBytes:       len(pretty),
		PrettyTokens:      pTok,
		MinifiedBytes:     minBuf.Len(),
		MinifiedTokens:    mTok,
		PackedBytes:       len(packed),
		PackedTokens:      tTok,
		SavedVsPrettyPct:  savedPretty,
		SavedVsMinPct:     savedMin,
		USDPer10kSaved:    usdSaved,
		RoundTripVerified: true,
	}, packed, nil
}

// DemoPayload returns a realistic 25-row API/tool JSON response (GitHub issues payload).
func DemoPayload() []byte {
	type issue struct {
		ID        int      `json:"id"`
		Title     string   `json:"title"`
		State     string   `json:"state"`
		Priority  string   `json:"priority"`
		Assignee  *string  `json:"assignee"`
		Comments  int      `json:"comments"`
		Labels    []string `json:"labels"`
		UpdatedAt string   `json:"updated_at"`
	}
	owners := []string{"alice", "bob", "carol", "dave"}
	priorities := []string{"high", "medium", "low"}
	issues := make([]issue, 0, 25)
	for i := 1; i <= 25; i++ {
		var who *string
		if i%5 != 0 {
			w := owners[i%len(owners)]
			who = &w
		}
		state := "open"
		if i%4 == 0 {
			state = "closed"
		}
		title := fmt.Sprintf("Fix latency spike in worker pool #%d", i)
		if i%7 == 0 {
			title = fmt.Sprintf("Retry backoff, queue #%d", i)
		}
		issues = append(issues, issue{
			ID:        1000 + i,
			Title:     title,
			State:     state,
			Priority:  priorities[i%len(priorities)],
			Assignee:  who,
			Comments:  i % 9,
			Labels:    []string{"bug", "backend"},
			UpdatedAt: fmt.Sprintf("2026-12-%02d", (i%27)+1),
		})
	}
	doc := map[string]any{
		"repository":  "acme/payments-api",
		"total_count": len(issues),
		"issues":      issues,
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return b
}
