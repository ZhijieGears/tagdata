package tagdata

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ZhijieGears/tagdata/internal/casejson"
)

// referenceFile holds another implementation's outputs for the cases of one case file (launchpad
// docs/platform/gears.md section 2.4, differential checks kept as tests). Reference names the implementation, its
// exact version and the runtime it ran in; NotExpressed are case fields it cannot give, each with why. An entry's
// Differs are the compared fields where it answers otherwise, and Skip says why an entry is not compared. Each reason
// is written next to the field. The header's Name is the candidate's name in candidates.yaml.
type referenceFile struct {
	Reference    referenceHeader   `json:"reference"`
	Cases        string            `json:"cases"`
	NotExpressed map[string]string `json:"not_expressed"`
	Entries      []referenceEntry  `json:"entries"`
}

type referenceHeader struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Runtime  string `json:"runtime"`
	Settings string `json:"settings"`
}

type referenceEntry struct {
	Params  map[string]any    `json:"params"`
	Value   any               `json:"value"`
	Result  map[string]any    `json:"result"`
	Differs map[string]string `json:"differs"`
	Skip    string            `json:"skip"`
}

func referenceKey(params, value any) string {
	if p, ok := params.(map[string]any); ok && len(p) == 0 {
		params = nil
	}
	b, _ := json.Marshal([]any{params, value})
	return string(b)
}

var referenceFields = map[string]func(r, c map[string]any) map[string]bool{
	"gs1-syntax-engine": engineAgrees,
	"epcpy":             epcpyAgrees,
	"ndeflib":           ndeflibAgrees,
	"accessgudid":       accessGUDIDAgrees,
}

var referenceNames = map[string]string{
	"gs1-syntax-engine": "GS1 Barcode Syntax Engine",
	"epcpy":             "epcpy",
	"ndeflib":           "ndeflib",
	"accessgudid":       "AccessGUDID Parse UDI API",
}

var referenceCaseFiles = map[string][]string{
	"gs1-syntax-engine": {"parse-gs1.json", "check-gs1-key.json"},
	"epcpy":             {"parse-epc.json", "encode-epc.json"},
	"ndeflib":           {"parse-ndef.json", "encode-ndef.json"},
	"accessgudid":       {"parse-udi.json"},
}

func TestReferenceOutputs(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("tests", "sources", "*.json"))
	want := 0
	for name, cases := range referenceCaseFiles {
		want += len(cases)
		for _, c := range cases {
			if !slices.Contains(files, filepath.Join("tests", "sources", name+"-"+c)) {
				t.Errorf("no tests/sources/%s-%s", name, c)
			}
		}
	}
	if len(files) != want {
		t.Errorf("%d reference files in tests/sources, want %d: one per reference and case file it is compared on", len(files), want)
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var r referenceFile
		if err := casejson.Decode(raw, &r); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		name := strings.TrimSuffix(filepath.Base(path), "-"+r.Cases)
		fields, ok := referenceFields[name]
		if !ok || name == filepath.Base(path) {
			t.Errorf("%s: no reference named %q comparing %s", path, name, r.Cases)
			continue
		}
		if r.Reference.Name != referenceNames[name] {
			t.Errorf("%s: the header names %q, not %q", path, r.Reference.Name, referenceNames[name])
		}
		for _, p := range referenceProblems(readCases(t, filepath.Join("tests", "cases", r.Cases)), r, fields) {
			t.Errorf("%s: %s", filepath.Base(path), p)
		}
	}
}

func referenceProblems(f caseFile, r referenceFile, fields func(r, c map[string]any) map[string]bool) []string {
	byKey := map[string]map[string]any{}
	for _, c := range f.Cases {
		byKey[referenceKey(c["params"], c["value"])] = c
	}
	var out []string
	if r.Reference.Name == "" || r.Reference.Version == "" || r.Reference.Runtime == "" {
		out = append(out, "no reference name, version and runtime")
	}
	for p, why := range r.NotExpressed {
		if why == "" {
			out = append(out, fmt.Sprintf("not_expressed %s without a reason", p))
		}
	}
	seen := map[string]bool{}
	for _, e := range r.Entries {
		k := referenceKey(e.Params, e.Value)
		c, ok := byKey[k]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%s is not a case of %s", k, r.Cases))
			continue
		case seen[k]:
			out = append(out, fmt.Sprintf("%s twice", k))
			continue
		}
		seen[k] = true
		if e.Skip != "" {
			if len(e.Differs) > 0 || e.Result != nil {
				out = append(out, fmt.Sprintf("%s: skipped, but with a result or differences", k))
			}
			continue
		}
		if e.Result == nil {
			out = append(out, fmt.Sprintf("%s: no result and no reason to skip", k))
			continue
		}
		agree := fields(e.Result, c)
		for _, field := range slices.Sorted(maps.Keys(agree)) {
			why, listed := e.Differs[field]
			switch {
			case listed && why == "":
				out = append(out, fmt.Sprintf("%s: %s differs without a reason", k, field))
			case listed && agree[field]:
				out = append(out, fmt.Sprintf("%s: %s is listed as differing but agrees", k, field))
			case !listed && !agree[field]:
				out = append(out, fmt.Sprintf("%s: the reference's %s differs from the case's: %v", k, field, e.Result))
			}
		}
		for field := range e.Differs {
			if _, ok := agree[field]; !ok {
				out = append(out, fmt.Sprintf("%s: %s is listed as differing, but is not compared here", k, field))
			}
		}
	}
	for _, c := range f.Cases {
		if k := referenceKey(c["params"], c["value"]); !seen[k] {
			out = append(out, fmt.Sprintf("case %s has no entry", k))
		}
	}
	return out
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func validAnd(r, c map[string]any, same func(field string) bool, fields ...string) map[string]bool {
	valid := r["valid"] == true
	out := map[string]bool{"valid": valid == (c["valid"] == true)}
	if valid && c["valid"] == true {
		for _, f := range fields {
			out[f] = same(f)
		}
	}
	return out
}

// The GS1 Barcode Syntax Engine 1.4.1 gives whether it takes the data, and for parseGs1 its bracketed AI data and
// Digital Link URI.
func engineAgrees(r, c map[string]any) map[string]bool {
	if _, key := r["input"]; key {
		return validAnd(r, c, nil)
	}
	return validAnd(r, c, func(f string) bool { return str(r, f) == str(c, f) }, "bracketed", "digital_link")
}

// epcpy 0.1.8 gives whether it takes the value and its Pure Identity URI.
func epcpyAgrees(r, c map[string]any) map[string]bool {
	return validAnd(r, c, func(f string) bool { return str(r, f) == str(c, f) }, "pure_identity")
}

// ndeflib 0.3.3 reads a record's TNF, type, ID and payload, and the text and URI of Text and URI records; it writes
// a message's bytes.
func ndeflibAgrees(r, c map[string]any) map[string]bool {
	return validAnd(r, c, func(f string) bool {
		if f == "message" {
			return str(r, f) == str(c, f)
		}
		return casejson.Same(ndefRecordsCompared(r[f]), ndefRecordsCompared(c[f]))
	}, ndeflibCompared(r)...)
}

func ndeflibCompared(r map[string]any) []string {
	if _, read := r["records"]; read {
		return []string{"records"}
	}
	return []string{"message"}
}

func ndefRecordsCompared(v any) any {
	recs, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]any, len(recs))
	for i, r := range recs {
		m, _ := r.(map[string]any)
		kept := map[string]any{}
		for _, k := range []string{"tnf", "type", "id", "payload", "text", "uri"} {
			if x, ok := m[k]; ok {
				kept[k] = x
			}
		}
		out[i] = kept
	}
	return out
}

// The AccessGUDID Parse UDI API v3 (https://accessgudid.nlm.nih.gov/resources/developers/v3/parse_udi_api) answers
// an error for a UDI it does not take, else the fields it reads under its own names.
var accessGUDIDField = map[string]string{
	"di": "di", "lot": "lotNumber", "serial": "serialNumber", "expiry": "expirationDate",
	"manufactured": "manufacturingDate", "donation": "donationId",
}

func accessGUDIDAgrees(r, c map[string]any) map[string]bool {
	answer := maps.Clone(r)
	answer["valid"] = r["error"] == nil
	v := str(c, "value")
	return validAnd(answer, c, func(f string) bool {
		got, want := str(r, accessGUDIDField[f]), str(c, f)
		switch {
		case f == "expiry" && str(c, "expiry_month") != "":
			want = str(c, "expiry_month") + "-01" // AccessGUDID (2026-12-06) gives a month as its first day
		case f == "donation" && len(got) == 15:
			got = got[:13] // the DIN without its two flag characters (ICCBBA ST-011 section 4.4)
		case str(c, "agency") == "hibcc" && got != want && strings.HasSuffix(v, got) &&
			strings.TrimSuffix(got, v[len(v)-1:]) == want:
			got = want // AccessGUDID keeps the Mod 43 check character in the last field (ANSI/HIBC 2.6 section 2.2.1.1)
		}
		return got == want
	}, "di", "lot", "serial", "expiry", "manufactured", "donation")
}
