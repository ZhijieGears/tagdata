// Command vectors writes the GS1 Barcode Syntax Engine 1.4.1's answers to the parseGs1 and checkGs1Key cases into
// ../tests/sources/gs1-syntax-engine (launchpad docs/platform/gears.md section 2.4): each case value read by the
// engine (bench/gs1engine, through cgo), and each key given to the engine as the value of its AI in brackets, a GTIN
// of 8, 12 or 13 digits padded to 14 as GS1 General Specifications section 3.3.2 writes it in AI (01). Run in bench/
// with go run ./vectors after changing those cases; the root module's tests compare the cases with them.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ZhijieGears/tagdata/bench/gs1engine"
)

type gs1Case struct {
	Params map[string]any `json:"params,omitempty"`
	Value  string         `json:"value"`
}

type answer struct {
	Params      map[string]any `json:"params,omitempty"`
	Value       string         `json:"value"`
	Input       string         `json:"input,omitempty"`
	Valid       bool           `json:"valid"`
	Bracketed   string         `json:"bracketed,omitempty"`
	DigitalLink string         `json:"digital_link,omitempty"`
}

// The AI each key of checkGs1Key is the value of (GS1 General Specifications section 3, contract/openapi.yaml).
var keyAIs = map[string]string{
	"gtin": "01", "sscc": "00", "gln": "414", "grai": "8003", "giai": "8004", "gsrn": "8018",
	"gdti": "253", "ginc": "401", "gsin": "402", "gcn": "255", "cpid": "8010", "gmn": "8013",
}

func main() {
	if err := run(filepath.Join("..", "tests")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(tests string) error {
	e := gs1engine.New()
	parse, err := read(filepath.Join(tests, "cases", "parse-gs1.json"))
	if err != nil {
		return err
	}
	var out []answer
	for _, c := range parse {
		a := answer{Params: c.Params, Value: c.Value}
		stem, _ := c.Params["digital_link_stem"].(string)
		a.Bracketed, a.DigitalLink, a.Valid = e.Read(c.Value, stem)
		out = append(out, a)
	}
	if err := write(filepath.Join(tests, "sources", "gs1-syntax-engine", "parse-gs1.json"), out); err != nil {
		return err
	}
	keys, err := read(filepath.Join(tests, "cases", "check-gs1-key.json"))
	if err != nil {
		return err
	}
	out = nil
	for _, c := range keys {
		key, _ := c.Params["key"].(string)
		ai, ok := keyAIs[key]
		if !ok {
			return fmt.Errorf("check-gs1-key.json %q: no AI for key %q", c.Value, key)
		}
		v := strings.TrimSpace(c.Value)
		if key == "gtin" && slices.Contains([]int{8, 12, 13}, len(v)) {
			v = strings.Repeat("0", 14-len(v)) + v
		}
		a := answer{Params: c.Params, Value: c.Value, Input: "(" + ai + ")" + v}
		if v != "" {
			a.Bracketed, _, a.Valid = e.Read(a.Input, "")
		}
		out = append(out, a)
	}
	return write(filepath.Join(tests, "sources", "gs1-syntax-engine", "check-gs1-key.json"), out)
}

func read(path string) ([]gs1Case, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Cases []gs1Case `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Cases, nil
}

func write(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
