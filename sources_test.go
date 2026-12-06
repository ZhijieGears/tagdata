package tagdata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ZhijieGears/tagdata/internal/casejson"
)

// The vectors in tests/sources are what other implementations answer for the cases (launchpad docs/platform/gears.md
// section 2.4): the GS1 Barcode Syntax Engine 1.4.1 (bench/vectors), epcpy 0.1.8 (bench/epcpy), ndeflib 0.3.3
// (bench/ndeflib) and the AccessGUDID Parse UDI API v3 (bench/accessgudid). Every case they read must agree with them, or be listed below with why the Gear answers
// otherwise.

type vector struct {
	Params map[string]any `json:"params"`
	Value  any            `json:"value"`
}

func vectorKey(params map[string]any, value any) string {
	if len(params) == 0 {
		params = nil
	}
	b, _ := json.Marshal([]any{params, value})
	return string(b)
}

func vectors[T any](t *testing.T, dir, file string, key func(T) string) map[string]T {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("tests", "sources", dir, file))
	if err != nil {
		t.Fatal(err)
	}
	var vs []T
	if err := casejson.Decode(b, &vs); err != nil {
		t.Fatalf("%s/%s: %v", dir, file, err)
	}
	out := map[string]T{}
	for _, v := range vs {
		out[key(v)] = v
	}
	return out
}

func caseKey(c map[string]any) string {
	p, _ := c["params"].(map[string]any)
	return vectorKey(p, c["value"])
}

func str(c map[string]any, k string) string {
	s, _ := c[k].(string)
	return s
}

func checkListed(t *testing.T, name string, reasons map[string]string, differs map[string]bool) {
	t.Helper()
	for v := range reasons {
		if !differs[v] {
			t.Errorf("%s: %q is listed as differing but agrees, or has no vector", name, v)
		}
	}
}

// The GS1 Barcode Syntax Engine 1.4.1 reads these otherwise by design of the contract.
var engineDiffers = map[string]string{
	"HtTp://a/b/00/006141411234567890": "the Gear takes the schemes http and https in lower case, as GS1 Digital Link URI Syntax 1.6 writes them; the engine compares the scheme without case (RFC 3986 section 3.1)",
	"]E02112345678900":                 "the Gear reads EAN/UPC primary data as AI (01) with the GTIN padded to 14 digits (GS1 General Specifications section 2.1.4); the engine gives no AI data for it",
	"]E402345673":                      "as ]E0: EAN-8 primary data read as AI (01)",
	"]J0TESTING":                       "plain data that is not a Digital Link URI is not GS1 data (contract: problem not_gs1); the engine accepts plain data",
}

func TestCasesAgainstTheSyntaxEngine(t *testing.T) {
	type answer struct {
		vector
		Valid       bool   `json:"valid"`
		Bracketed   string `json:"bracketed"`
		DigitalLink string `json:"digital_link"`
	}
	key := func(a answer) string { return vectorKey(a.Params, a.Value) }
	differs := map[string]bool{}
	for _, file := range []string{"parse-gs1.json", "check-gs1-key.json"} {
		engine := vectors(t, "gs1-syntax-engine", file, key)
		for _, c := range readCases(t, filepath.Join("tests", "cases", file)).Cases {
			a, ok := engine[caseKey(c)]
			if !ok {
				t.Errorf("%s %q: no vector; run go run ./vectors in bench", file, c["value"])
				continue
			}
			same := a.Valid == (c["valid"] == true)
			if same && a.Valid && file == "parse-gs1.json" {
				same = a.Bracketed == str(c, "bracketed") && a.DigitalLink == str(c, "digital_link")
			}
			v, _ := c["value"].(string)
			if !same {
				differs[v] = true
				if _, listed := engineDiffers[v]; !listed {
					t.Errorf("%s %q: the engine answers %+v", file, v, a)
				}
			}
		}
	}
	checkListed(t, "gs1-syntax-engine", engineDiffers, differs)
}

// epcpy 0.1.8 reads these otherwise; the cases follow TDS 2.3.
var epcpyDiffers = map[string]string{
	"3B0E0CF5E76C9047759AD00373DC7602E7200": "an ADI-var EPC written to whole hex digits as TDS 2.3 annex E.3 writes it; epcpy refuses an odd number of hex digits",
	"3106C4409047E140075BCD15":              "the 24 reserved bits of SSCC-96 are not zero (TDS 2.3 section 14.5.2); epcpy ignores them",
	"(414)9526567890126":                    "a GLN without AI 254 is an SGLN with extension 0 (TDS 2.3 section 7.4); epcpy refuses it",
	"(01)00000095010939(21)1":               "a GTIN-8 has an 8-digit company prefix padded to the EPC's (TDS 2.3 section 7.3.2); epcpy splits it by the given length or refuses it",
	"(01)09521141123454(10)L1(21)7":         "an SGTIN takes AI 01 and 21 whatever else the element string holds (TDS 2.3 section 7.3); epcpy refuses another AI",
	"(01)02000001123454(21)1":               "GTINs with the prefixes for restricted circulation have no EPC (TDS 2.3 section 7.3.1); epcpy encodes them",
	"(01)09521141123455(21)1":               "a wrong GTIN check digit (GS1 General Specifications section 7.9); epcpy does not check it",
}

func TestCasesAgainstEPCPY(t *testing.T) {
	type answer struct {
		vector
		EPCPY string `json:"epcpy"`
	}
	key := func(a answer) string { return vectorKey(a.Params, a.Value) }
	differs := map[string]bool{}
	for _, file := range []string{"parse-epc.json", "encode-epc.json"} {
		epcpy := vectors(t, "epcpy", file, key)
		read := 0
		for _, c := range readCases(t, filepath.Join("tests", "cases", file)).Cases {
			k := caseKey(c)
			if file == "parse-epc.json" {
				k = vectorKey(nil, c["value"])
			}
			a, ok := epcpy[k]
			if !ok {
				continue
			}
			read++
			want := "invalid"
			if c["valid"] == true {
				want = str(c, "pure_identity")
			}
			if v, _ := c["value"].(string); a.EPCPY != want {
				differs[v] = true
				if _, listed := epcpyDiffers[v]; !listed {
					t.Errorf("%s %q %v: epcpy gives %q, the case %q", file, v, c["params"], a.EPCPY, want)
				}
			}
		}
		if read != len(epcpy) {
			t.Errorf("%s: %d vectors, %d of them match a case; run bench/epcpy/vectors.py", file, len(epcpy), read)
		}
	}
	checkListed(t, "epcpy", epcpyDiffers, differs)
}

// ndeflib 0.3.3 reads or writes these otherwise; the cases follow the NFC Forum specifications and, where ndeflib
// does not check a rule, android.nfc.NdefRecord (Android 14).
var ndeflibDiffers = map[string]string{
	"B1010C55046578616D706C652E636F6D3600042F612F625600022F63":           "chunks joined into one record as android.nfc.NdefRecord.parse joins them (NDEF 1.0 section 2.3.3); ndeflib reads each chunk as a record",
	"BA0A0201746578742F706C61696E78616206000000000263645101045402656E7A": "chunks joined as above",
	"D101075482656E00410042": "UTF-16 text without a byte order mark is big-endian (Text RTD 1.0 section 3.2.1); ndeflib reads it in the machine's order",
	"":                       "no bytes is no NDEF message (NDEF 1.0 section 2.4: a message has at least one record); ndeflib reads no records",
	"D0000000":               "bytes after the record with ME (NDEF 1.0 section 3.2.2); ndeflib stops at ME",
	"D60000":                 "TNF 6 only in the middle and last chunks (NDEF 1.0 section 3.2.6), as Android checks; ndeflib takes it",
	"D40300616263":           "an external type is domain:type (NFC Forum RTD 1.0 section 2.4); ndeflib does not check the form",
	"D10300412042":           "a well-known type has no space (NFC Forum RTD 1.0 section 2.3); ndeflib does not check the characters",
	"D101045442656E41":       "bit 6 of the Text status byte is reserved and must be 0 (Text RTD 1.0 section 3.2.1); ndeflib ignores it",
	"D101045402655F41":       "a language code has letters, digits and hyphens (Text RTD 1.0 section 3.2.1, RFC 3066); ndeflib does not check it",
	"D1021653709101025504611101045402656E615101045402656E62": "two titles in one language (Smart Poster RTD 1.0 section 3.3.2); ndeflib only checks the URI records",
	"D1021453709101025504611103016163740051030161637401":     "two action records (Smart Poster RTD 1.0 section 3.3.3); ndeflib only checks the URI records",
	"B101035402656E5E0001017861":                             "a chunk with ME before the last chunk (NDEF 1.0 section 2.3.3), as Android checks; ndeflib does not join chunks",
	"B00000560000":                                           "an empty record cannot be chunked, as Android checks; ndeflib does not join chunks",
	`{"records":[{"text":{"encoding":"utf-16","language":"de","text":"Grüße"}}]}`: "UTF-16 text written big-endian without a byte order mark (Text RTD 1.0 section 3.2.1); ndeflib writes a byte order mark and the machine's order",
}

func TestCasesAgainstNDEFLib(t *testing.T) {
	type answer struct {
		vector
		NDEFLib json.RawMessage `json:"ndeflib"`
	}
	key := func(a answer) string { return vectorKey(nil, a.Value) }
	differs := map[string]bool{}
	read := readCases(t, filepath.Join("tests", "cases", "parse-ndef.json")).Cases
	lib := vectors(t, "ndeflib", "parse-ndef.json", key)
	for _, c := range read {
		if c["params"] != nil {
			continue
		}
		v, _ := c["value"].(string)
		a, ok := lib[vectorKey(nil, v)]
		if !ok {
			t.Errorf("parse-ndef %q: no vector; run bench/ndeflib/vectors.py", v)
			continue
		}
		var got any
		_ = casejson.Decode(a.NDEFLib, &got)
		want := any("invalid")
		if c["valid"] == true {
			want = ndefRecordsCompared(c["records"])
		}
		if !casejson.Same(ndefRecordsCompared(got), want) {
			differs[v] = true
			if _, listed := ndeflibDiffers[v]; !listed {
				t.Errorf("parse-ndef %q: ndeflib reads %s", v, a.NDEFLib)
			}
		}
	}
	written := vectors(t, "ndeflib", "encode-ndef.json", key)
	for _, c := range readCases(t, filepath.Join("tests", "cases", "encode-ndef.json")).Cases {
		if c["valid"] != true {
			continue
		}
		k, _ := json.Marshal(c["value"])
		a, ok := written[vectorKey(nil, c["value"])]
		if !ok {
			t.Errorf("encode-ndef %s: no vector; run bench/ndeflib/vectors.py", k)
			continue
		}
		var hex string
		_ = json.Unmarshal(a.NDEFLib, &hex)
		if hex != str(c, "message") {
			differs[string(k)] = true
			if _, listed := ndeflibDiffers[string(k)]; !listed {
				t.Errorf("encode-ndef %s: ndeflib writes %s", k, hex)
			}
		}
	}
	checkListed(t, "ndeflib", ndeflibDiffers, differs)
}

// ndeflib 0.3.3 gives a record's TNF, type, ID and payload, and the text and URI of Text and URI records.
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

// The AccessGUDID Parse UDI API v3 (read 2026-12-06) reads these valid cases otherwise or not at all; the cases follow
// the agencies' standards.
var accessGUDIDDiffers = map[string]string{
	"+A123BJC5D6E71/$$5052713C001+": "AccessGUDID gives no DI when the secondary data's lot ends in + (ANSI/HIBC 2.6 section 2.2.1.1 makes it the check character)",
	"+A123BJC5D6E71/05271S":         "a secondary data field without a flag starts with a Julian date YYJJJ (ANSI/HIBC 2.6 section 2.2.2); AccessGUDID does not read it",
	"+A123BJC5D6E71/052713C0011":    "as above: the Julian date followed by a lot",
	"]C0+A123BJC5D6E71G":            "an AIM symbology identifier before the data (ISO/IEC 15424); AccessGUDID refuses it",
	"]d2010952012345678817251200":   "as above",
	"=+06000=/A9999XYZ100T0476=,000025=A99972312345600=>025032=}023032&,1000000000000XYZ123": "the ISBT 128 compound message header =+ (ICCBBA ST-011 section 4.3); AccessGUDID refuses it",
	"=+04000=/A9997XYZ100T0479=A99992312345600=,000012=>025031":                              "as above",
	"[)>\x1e05\x1d0109520123456788\x1d10ABC\x1e\x04":                                         "GS1 data in an ISO/IEC 15434 format 05 message; AccessGUDID refuses the envelope",
	"https://id.gs1.org/01/09520123456788/10/ABC?17=251231":                                  "a GS1 Digital Link URI (GS1 Digital Link URI Syntax 1.6); AccessGUDID refuses it",
}

func TestCasesAgainstAccessGUDID(t *testing.T) {
	type answer struct {
		vector
		AccessGUDID map[string]any `json:"accessgudid"`
	}
	key := func(a answer) string { return vectorKey(nil, a.Value) }
	gudid := vectors(t, "accessgudid", "parse-udi.json", key)
	differs := map[string]bool{}
	for _, c := range readCases(t, filepath.Join("tests", "cases", "parse-udi.json")).Cases {
		v, _ := c["value"].(string)
		a, ok := gudid[vectorKey(nil, v)]
		agency := str(c, "agency")
		if !ok {
			if agency == "gs1" || agency == "hibcc" || agency == "iccbba" {
				t.Errorf("parse-udi %q: no vector; run bench/accessgudid/vectors.py", v)
			}
			continue
		}
		if c["valid"] != true {
			continue
		}
		expiry := str(c, "expiry")
		if m := str(c, "expiry_month"); m != "" {
			expiry = m + "-01" // AccessGUDID Parse UDI API v3 (2026-12-06) gives a month as its first day
		}
		want := map[string]string{
			"di": str(c, "di"), "lotNumber": str(c, "lot"), "serialNumber": str(c, "serial"), "expirationDate": expiry,
			"manufacturingDate": str(c, "manufactured"), "donationId": str(c, "donation"),
		}
		same := a.AccessGUDID["error"] == nil
		for field, w := range want {
			got, _ := a.AccessGUDID[field].(string)
			switch {
			case field == "donationId" && len(got) == 15:
				got = got[:13] // the DIN without its two flag characters (ICCBBA ST-011 section 4.4)
			case agency == "hibcc" && got != w && strings.HasSuffix(v, got) && strings.TrimSuffix(got, v[len(v)-1:]) == w:
				got = w // AccessGUDID keeps the Mod 43 check character in the last field (ANSI/HIBC 2.6 section 2.2.1.1)
			}
			same = same && got == w
		}
		if !same {
			differs[v] = true
			if _, listed := accessGUDIDDiffers[v]; !listed {
				t.Errorf("parse-udi %q: AccessGUDID answers %v", v, a.AccessGUDID)
			}
		}
	}
	checkListed(t, "accessgudid", accessGUDIDDiffers, differs)
}
