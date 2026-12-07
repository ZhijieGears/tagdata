// Command vectors writes the GS1 Barcode Syntax Engine 1.4.1's answers to the parseGs1 and checkGs1Key cases into
// ../tests/sources/gs1-syntax-engine-<case file> (launchpad docs/platform/gears.md section 2.4): each case value read
// by the engine (bench/gs1engine, through cgo), and each key given to the engine as the value of its AI in brackets, a
// GTIN of 8, 12 or 13 digits padded to 14 as GS1 General Specifications section 3.3.2 writes it in AI (01). The
// differences and skips written by hand in the current files are kept by case; the root module's tests
// (reference_test.go) compare the entries with the cases. Run in bench/ with go run ./vectors after changing those
// cases or the engine's version.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ZhijieGears/tagdata/bench/gs1engine"
)

// reference names the engine exactly as candidates.yaml does, with its version and runtime and how it is called
// (launchpad docs/platform/gears.md section 2.4).
var reference = header{
	Name: "GS1 Barcode Syntax Engine", Version: "1.4.1", Runtime: "C through cgo, Go 1.27",
	Settings: "bench/gs1engine: gs1_encoder_setDataStr or setAIdataStr, then getAIdataStr and getDLuri",
}

type header struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Runtime  string `json:"runtime"`
	Settings string `json:"settings,omitempty"`
}

type gs1Case struct {
	Params map[string]any `json:"params"`
	Value  string         `json:"value"`
}

type file struct {
	Reference    header            `json:"reference"`
	Cases        string            `json:"cases"`
	NotExpressed map[string]string `json:"not_expressed"`
	Entries      []entry           `json:"entries"`
}

type entry struct {
	Params  map[string]any    `json:"params"`
	Value   string            `json:"value"`
	Result  map[string]any    `json:"result,omitempty"`
	Differs map[string]string `json:"differs,omitempty"`
	Skip    string            `json:"skip,omitempty"`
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
	if err := write(tests, "parse-gs1.json", func(c gs1Case) (map[string]any, string, error) {
		stem, _ := c.Params["digital_link_stem"].(string)
		bracketed, dl, valid := e.Read(c.Value, stem)
		return result(map[string]any{"valid": valid, "bracketed": bracketed, "digital_link": dl}), "", nil
	}); err != nil {
		return err
	}
	return write(tests, "check-gs1-key.json", func(c gs1Case) (map[string]any, string, error) {
		key, _ := c.Params["key"].(string)
		ai, ok := keyAIs[key]
		if !ok {
			return nil, "", fmt.Errorf("check-gs1-key.json %q: no AI for key %q", c.Value, key)
		}
		v := strings.TrimSpace(c.Value)
		if v == "" {
			return nil, "an empty value: nothing to give the engine as the AI's value", nil
		}
		if key == "gtin" && slices.Contains([]int{8, 12, 13}, len(v)) {
			v = strings.Repeat("0", 14-len(v)) + v
		}
		input := "(" + ai + ")" + v
		bracketed, _, valid := e.Read(input, "")
		return result(map[string]any{"input": input, "valid": valid, "bracketed": bracketed}), "", nil
	})
}

func result(r map[string]any) map[string]any {
	for k, v := range r {
		if v == "" {
			delete(r, k)
		}
	}
	return r
}

func key(params map[string]any, value string) string {
	if len(params) == 0 {
		params = nil
	}
	b, _ := json.Marshal([]any{params, value})
	return string(b)
}

func write(tests, cases string, answer func(gs1Case) (map[string]any, string, error)) error {
	b, err := os.ReadFile(filepath.Join(tests, "cases", cases))
	if err != nil {
		return err
	}
	var cf struct {
		Cases []gs1Case `json:"cases"`
	}
	if err := json.Unmarshal(b, &cf); err != nil {
		return fmt.Errorf("%s: %w", cases, err)
	}
	path := filepath.Join(tests, "sources", "gs1-syntax-engine-"+cases)
	out := file{Reference: reference, Cases: cases, NotExpressed: map[string]string{}}
	kept := map[string]entry{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &out); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, e := range out.Entries {
			kept[key(e.Params, e.Value)] = e
		}
		out.Reference, out.Entries = reference, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, c := range cf.Cases {
		r, skip, err := answer(c)
		if err != nil {
			return err
		}
		e := entry{Params: c.Params, Value: c.Value, Result: r, Skip: skip}
		if old, ok := kept[key(c.Params, c.Value)]; ok {
			e.Differs = old.Differs
			if old.Skip != "" && skip == "" {
				e.Result, e.Skip = nil, old.Skip
			}
		}
		out.Entries = append(out.Entries, e)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
