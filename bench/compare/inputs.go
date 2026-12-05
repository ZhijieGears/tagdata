package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Input struct {
	Value  string
	Params map[string]any
	Want   string
}

func root(parts ...string) string { return filepath.Join(append([]string{"..", ".."}, parts...)...) }

type gs1Case struct {
	Params        map[string]any `json:"params"`
	Value         string         `json:"value"`
	Valid         bool           `json:"valid"`
	Form          string         `json:"form"`
	Bracketed     string         `json:"bracketed"`
	DigitalLink   string         `json:"digital_link"`
	Normalized    string         `json:"normalized"`
	ElementString string         `json:"element_string"`
}

func cases(file string) []gs1Case {
	b, err := os.ReadFile(root("tests", "cases", file))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []gs1Case `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	return f.Cases
}

const invalid = "invalid"

func aiInputs() []Input {
	var out []Input
	for _, c := range cases("parse-gs1.json") {
		if c.Params == nil && !isURI(c.Value) {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, c.Bracketed)})
		}
	}
	return out
}

func dlInputs() []Input {
	var out []Input
	for _, c := range cases("parse-gs1.json") {
		if c.Params == nil && isURI(c.Value) {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, c.Bracketed+" "+c.DigitalLink)})
		}
	}
	return out
}

func keyInputs() []Input {
	var out []Input
	for _, c := range cases("check-gs1-key.json") {
		out = append(out, Input{Value: c.Value, Params: c.Params, Want: ifValid(c.Valid, c.Normalized)})
	}
	return out
}

type udiCase struct {
	Value        string `json:"value"`
	Valid        bool   `json:"valid"`
	Di           string `json:"di"`
	Lot          string `json:"lot"`
	Serial       string `json:"serial"`
	Expiry       string `json:"expiry"`
	ExpiryMonth  string `json:"expiry_month"`
	Manufactured string `json:"manufactured"`
	Donation     string `json:"donation"`
}

func udiAnswer(c udiCase) string {
	return ifValid(c.Valid, strings.Join([]string{c.Di, c.Lot, c.Serial, c.Expiry, c.ExpiryMonth, c.Manufactured, c.Donation}, "|"))
}

func udiInputs() []Input {
	b, err := os.ReadFile(root("tests", "cases", "parse-udi.json"))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []udiCase `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	out := make([]Input, len(f.Cases))
	for i, c := range f.Cases {
		out[i] = Input{Value: c.Value, Want: udiAnswer(c)}
	}
	return out
}

type epcCase struct {
	Params       map[string]any `json:"params"`
	Value        string         `json:"value"`
	Valid        bool           `json:"valid"`
	Form         string         `json:"form"`
	PureIdentity string         `json:"pure_identity"`
}

func epcCases(file string) []epcCase {
	b, err := os.ReadFile(root("tests", "cases", file))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []epcCase `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	return f.Cases
}

func epcBinaryInputs() []Input {
	var out []Input
	for _, c := range epcCases("parse-epc.json") {
		if c.Value != "" && !strings.HasPrefix(c.Value, "urn:") {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, c.PureIdentity)})
		}
	}
	return out
}

func epcGS1Inputs() []Input {
	var out []Input
	for _, c := range epcCases("encode-epc.json") {
		if c.Value != "" && !strings.HasPrefix(c.Value, "urn:") && c.Params["coding"] == nil {
			out = append(out, Input{Value: c.Value, Params: c.Params, Want: ifValid(c.Valid, c.PureIdentity)})
		}
	}
	return out
}

func ifValid(valid bool, s string) string {
	if valid {
		return s
	}
	return invalid
}

func isURI(v string) bool { return strings.HasPrefix(strings.ToLower(v), "http") }
