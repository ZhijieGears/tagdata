package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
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
	DigitalLink  string         `json:"digital_link"`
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

// plusHeader tells the binary encodings of the coding schemes introduced in TDS 2.x (headers E6 to FD, TDS 2.3
// table 14-1).
func plusHeader(v string) bool {
	h := strings.ToUpper(v[:min(2, len(v))])
	return h >= "E6" && h <= "FD"
}

func epcBinaryInputs() []Input {
	var out []Input
	for _, c := range epcCases("parse-epc.json") {
		if c.Value != "" && !strings.HasPrefix(c.Value, "urn:") && !plusHeader(c.Value) {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, c.PureIdentity)})
		}
	}
	return out
}

func epcPlusInputs() []Input {
	var out []Input
	for _, c := range epcCases("parse-epc.json") {
		if len(c.Params) == 0 && plusHeader(c.Value) {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, c.DigitalLink)})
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

type ndefCase struct {
	Value   string           `json:"value"`
	Valid   bool             `json:"valid"`
	Records []gen.NdefRecord `json:"records"`
}

func ndefCases() []ndefCase {
	b, err := os.ReadFile(root("tests", "cases", "parse-ndef.json"))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	var out []ndefCase
	for _, raw := range f.Cases {
		var p struct {
			Params map[string]any `json:"params"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			panic(err)
		}
		if p.Params != nil {
			continue
		}
		var r gen.NdefResult
		if err := r.UnmarshalJSON(raw); err != nil {
			panic(err)
		}
		out = append(out, ndefCase{Value: r.Value, Valid: r.Valid, Records: r.Records})
	}
	return out
}

func ndefMessageInputs() []Input {
	var out []Input
	for _, c := range ndefCases() {
		out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, ndefFields(c.Records))})
	}
	return out
}

func ndefTypeInputs() []Input {
	var out []Input
	for _, c := range ndefCases() {
		if slices.ContainsFunc(c.Records, func(r gen.NdefRecord) bool {
			return r.Tnf == gen.NdefTnfWellKnown && (r.Type == "T" || r.Type == "U" || r.Type == "Sp")
		}) {
			out = append(out, Input{Value: c.Value, Want: ifValid(c.Valid, ndefContent(c.Records))})
		}
	}
	return out
}

func ndefFields(recs []gen.NdefRecord) string {
	parts := make([]string, len(recs))
	for i, r := range recs {
		parts[i] = strings.Join([]string{string(r.Tnf), r.Type, r.ID, r.Payload}, "|")
	}
	return strings.Join(parts, ";")
}

func ndefContent(recs []gen.NdefRecord) string {
	parts := make([]string, len(recs))
	for i, r := range recs {
		switch {
		case r.Text.Set:
			parts[i] = ndefTextString(r.Text.Value)
		case r.URI.Set:
			parts[i] = "U:" + r.URI.Value
		case r.SmartPoster.Set:
			sp := r.SmartPoster.Value
			s := []string{"Sp:" + sp.URI}
			for _, t := range sp.Titles {
				s = append(s, ndefTextString(t))
			}
			s = append(s, string(sp.Action.Or("")), strconv.FormatInt(sp.Size.Or(-1), 10), sp.Type.Or(""))
			for _, ic := range sp.Icons {
				s = append(s, ic.Type+"="+ic.Data)
			}
			parts[i] = strings.Join(s, "|")
		}
	}
	return strings.Join(parts, ";")
}

func ndefTextString(t gen.NdefText) string {
	return "T:" + t.Language.Value + ":" + string(t.Encoding.Value) + ":" + t.Text
}
