package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/tabknit/internal/tab"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "pack":
		return runPack(args[1:], stdin, stdout, stderr)
	case "unpack":
		return runUnpack(args[1:], stdin, stdout, stderr)
	case "bench":
		return runBench(args[1:], stdin, stdout, stderr)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "tabknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "tabknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `tabknit — Lossless tabular JSON-to-LLM token compressor & round-trip verifier

Usage:
  tabknit pack   [input.json|-] [--out packed.tab]
  tabknit unpack [packed.tab|-] [--pretty] [--out restored.json]
  tabknit bench  [input.json|-] [--format table|json]
  tabknit demo
  tabknit version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func readInput(posArgs []string, stdin io.Reader) (string, []byte, error) {
	if len(posArgs) == 0 || posArgs[0] == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "stdin", nil, err
		}
		return "stdin", b, nil
	}
	b, err := os.ReadFile(posArgs[0])
	if err != nil {
		return posArgs[0], nil, err
	}
	return posArgs[0], b, nil
}

func runPack(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "", "optional output file path")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{"--out": true, "-out": true})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	_, raw, err := readInput(posArgs, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "tabknit pack: %v\n", err)
		return 2
	}
	packed, err := tab.Pack(raw)
	if err != nil {
		fmt.Fprintf(stderr, "tabknit pack: %v\n", err)
		return 1
	}
	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(packed), 0o644); err != nil {
			fmt.Fprintf(stderr, "tabknit pack: write %s: %v\n", *outPath, err)
			return 2
		}
		fmt.Fprintf(stdout, "Packed %d -> %d bytes (round-trip verified) -> %s\n", len(raw), len(packed), *outPath)
		return 0
	}
	fmt.Fprint(stdout, packed)
	return 0
}

func runUnpack(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("unpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "", "optional output JSON file path")
	pretty := fs.Bool("pretty", false, "indent output JSON")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{"--out": true, "-out": true})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	_, raw, err := readInput(posArgs, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "tabknit unpack: %v\n", err)
		return 2
	}
	restored, err := tab.Unpack(string(raw))
	if err != nil {
		fmt.Fprintf(stderr, "tabknit unpack: %v\n", err)
		return 1
	}
	if *pretty {
		var buf bytes.Buffer
		if err := json.Indent(&buf, restored, "", "  "); err == nil {
			restored = buf.Bytes()
		}
	}
	restored = append(restored, '\n')
	if *outPath != "" {
		if err := os.WriteFile(*outPath, restored, 0o644); err != nil {
			fmt.Fprintf(stderr, "tabknit unpack: write %s: %v\n", *outPath, err)
			return 2
		}
		fmt.Fprintf(stdout, "Restored JSON (%d bytes) -> %s\n", len(restored), *outPath)
		return 0
	}
	_, _ = stdout.Write(restored)
	return 0
}

func runBench(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table or json")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{"--format": true, "-format": true})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	src, raw, err := readInput(posArgs, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "tabknit bench: %v\n", err)
		return 2
	}
	rep, _, err := tab.Benchmark(src, raw)
	if err != nil {
		fmt.Fprintf(stderr, "tabknit bench: %v\n", err)
		return 1
	}
	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, tab.FormatBenchTable(rep))
	case "json":
		b, err := tab.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "tabknit bench: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "tabknit bench: unsupported format %q\n", *format)
		return 2
	}
	return 0
}

func runDemo(stdout, stderr io.Writer) int {
	rep, packed, err := tab.Benchmark("demo/github-issues-25.json", tab.DemoPayload())
	if err != nil {
		fmt.Fprintf(stderr, "tabknit demo: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, tab.FormatBenchTable(rep))
	fmt.Fprintln(stdout, "Sample Packed Output (first 8 lines):")
	fmt.Fprintln(stdout, "------------------------------------------------------------")
	lines := strings.Split(strings.TrimSpace(packed), "\n")
	limit := 8
	if len(lines) < limit {
		limit = len(lines)
	}
	for i := 0; i < limit; i++ {
		fmt.Fprintln(stdout, lines[i])
	}
	fmt.Fprintf(stdout, "... (%d total lines)\n", len(lines))
	return 0
}
