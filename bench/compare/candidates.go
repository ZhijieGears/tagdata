package compare

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	solatyolo "github.com/SolaTyolo/go-gs1"
	pn532 "github.com/ZaparooProject/go-pn532/pkg/ndef"
	adippel "github.com/adippel/gs1engine-go"
	galenzo "github.com/galenzo17/gs1-go"
	intelepc "github.com/intel/rsp-sw-toolkit-im-suite-tagcode/epc"
	"github.com/iomz/gosstrak/tdt"

	"github.com/ZhijieGears/tagdata/gen"
	"github.com/ZhijieGears/tagdata/ops"

	"github.com/ZhijieGears/tagdata/bench/gs1engine"
	"github.com/ZhijieGears/tagdata/bench/packs"
)

type Candidate struct {
	Name      string
	Prepare   func(in Input) func() string
	Footprint string
}

const Own = "自己写"

type Part struct {
	Name       string
	Inputs     func() []Input
	Candidates []Candidate
}

func byValue(f func(v string) string) func(Input) func() string {
	return func(in Input) func() string { return func() string { return f(in.Value) } }
}

var dictionary = sync.OnceValue(func() *ops.GS1Dictionary { return packs.GS1(root()) })

var today = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

func ownParse(dl bool) func(Input) func() string {
	return func(in Input) func() string {
		d := dictionary()
		return func() string {
			r := ops.ParseGS1(d, in.Value, ops.CanonicalStem, today)
			if !r.Valid {
				return invalid
			}
			if dl {
				return r.Bracketed.Value + " " + r.DigitalLink.Value
			}
			return r.Bracketed.Value
		}
	}
}

func engineParse(dl bool) func(Input) func() string {
	return func(in Input) func() string {
		e := gs1engine.New()
		return func() string {
			b, uri, ok := e.Read(in.Value)
			if !ok {
				return invalid
			}
			if dl {
				return b + " " + uri
			}
			return b
		}
	}
}

func bracketed(pairs [][2]string) string {
	var b strings.Builder
	for _, p := range pairs {
		b.WriteString("(" + p[0] + ")" + strings.ReplaceAll(p[1], "(", `\(`))
	}
	return b.String()
}

// galenzo17/gs1-go v0.1.1-0.20261113204946-298cecd512e1 checks AI associations and check digits only when asked (ParseOptions).
func galenzoParse(v string) string {
	b, err := galenzo.ParseWithOptions(v, galenzo.ParseOptions{ValidateAssociations: true, ValidateCheckDigits: true})
	if err != nil {
		return invalid
	}
	pairs := make([][2]string, len(b.Elements))
	for i, e := range b.Elements {
		pairs[i] = [2]string{e.AI, e.Value}
	}
	return bracketed(pairs)
}

func adippelParse(v string) string {
	m, err := adippel.ParseMessage(v)
	if err != nil {
		return invalid
	}
	pairs := make([][2]string, len(m.Elements))
	for i, e := range m.Elements {
		pairs[i] = [2]string{e.AI, e.DataField}
	}
	return bracketed(pairs)
}

// SolaTyolo/go-gs1 v0.0.0-20260624061613-461d776e8c02 checks the check digits of GTIN, SSCC and GSIN only when asked (ValidateCheckDigits).
func solatyoloParse(v string) string {
	p, err := solatyolo.Parse(v)
	if err != nil || solatyolo.ValidateCheckDigits(p) != nil {
		return invalid
	}
	pairs := make([][2]string, len(p.Elements))
	for i, e := range p.Elements {
		pairs[i] = [2]string{e.AI, e.Value}
	}
	return bracketed(pairs)
}

var keyAIs = map[string]string{
	"gtin": "01", "sscc": "00", "gln": "414", "grai": "8003", "giai": "8004", "gsrn": "8018",
	"gdti": "253", "ginc": "401", "gsin": "402", "gcn": "255", "cpid": "8010", "gmn": "8013",
}

func key(in Input) string { return fmt.Sprint(in.Params["key"]) }

func normalized(in Input) string {
	v := strings.TrimSpace(in.Value)
	if key(in) == "gtin" && slices.Contains([]int{8, 12, 13}, len(v)) {
		v = strings.Repeat("0", 14-len(v)) + v
	}
	return v
}

func ownKey(in Input) func() string {
	d := dictionary()
	k := gen.CheckGs1KeyRequestKey(key(in))
	return func() string {
		r := ops.CheckGS1Key(d, k, in.Value)
		return ifValid(r.Valid, r.Normalized.Value)
	}
}

func engineKey(in Input) func() string {
	e := gs1engine.New()
	ai := keyAIs[key(in)]
	return func() string {
		v := normalized(in)
		if v == "" {
			return invalid
		}
		_, _, ok := e.Read("(" + ai + ")" + v)
		return ifValid(ok, v)
	}
}

func checkedBy(checks map[string]func(string) bool) func(Input) func() string {
	return func(in Input) func() string {
		check, ok := checks[key(in)]
		return func() string {
			if !ok {
				return "unsupported"
			}
			v := normalized(in)
			return ifValid(check(v), v)
		}
	}
}

func noError(f func(string) error) func(string) bool {
	return func(v string) bool { return f(v) == nil }
}

func numericKey(n int) func(string) bool {
	return func(v string) bool { return len(v) == n && solatyolo.IsNumericKey(v) }
}

var Parts = []Part{
	{"AI 元素串", aiInputs, []Candidate{
		{Own, ownParse(false), "own"},
		{"GS1 Barcode Syntax Engine@cgo", engineParse(false), "gs1engine"},
		{"galenzo17/gs1-go", byValue(galenzoParse), "gs1-go"},
		{"adippel/gs1engine-go", byValue(adippelParse), "gs1engine-go"},
		{"SolaTyolo/go-gs1", byValue(solatyoloParse), "go-gs1"},
	}},
	{"GS1 数字链接 URI", dlInputs, []Candidate{
		{Own, ownParse(true), "own"},
		{"GS1 Barcode Syntax Engine@cgo", engineParse(true), "gs1engine"},
	}},
	{"EPC 二进制", epcBinaryInputs, []Candidate{
		{Own, ownEPC, "own"},
		{"intel/rsp-sw-toolkit-im-suite-tagcode", byValue(intelEPC), "tagcode"},
		{"iomz/gosstrak", byValue(gosstrakEPC), "gosstrak"},
	}},
	{"EPC 二进制（TDS 2.x 的“+”与“++”方案）", epcPlusInputs, []Candidate{
		{Own, ownEPCPlus, "own"},
	}},
	{"EPC 与 GS1 数据", epcGS1Inputs, []Candidate{
		{Own, ownGS1EPC, "own"},
	}},
	{"NDEF 消息", ndefMessageInputs, []Candidate{
		{Own, byValue(ownNDEFMessage), "own"},
		{"ZaparooProject/go-pn532", byValue(pn532Message), "go-pn532"},
	}},
	{"NDEF 记录类型", ndefTypeInputs, []Candidate{
		{Own, byValue(ownNDEFContent), "own"},
		{"ZaparooProject/go-pn532", byValue(pn532Content), "go-pn532"},
	}},
	{"UDI", udiInputs, []Candidate{
		{Own, ownUDI, "own"},
	}},
	{"GS1 标识代码", keyInputs, []Candidate{
		{Own, ownKey, "own"},
		{"GS1 Barcode Syntax Engine@cgo", engineKey, "gs1engine"},
		{"galenzo17/gs1-go", checkedBy(map[string]func(string) bool{
			"gtin": noError(galenzo.ValidateGTIN), "sscc": noError(galenzo.ValidateSSCC), "gln": noError(galenzo.ValidateGLN),
			"gsin": noError(galenzo.ValidateGSIN), "gsrn": noError(galenzo.ValidateGSRN),
		}), "gs1-go"},
		{"SolaTyolo/go-gs1", checkedBy(map[string]func(string) bool{
			"gtin": solatyolo.IsGTIN, "sscc": solatyolo.IsSSCC, "gsin": solatyolo.IsGSIN,
			"gln": numericKey(13), "gsrn": numericKey(18),
		}), "go-gs1"},
	}},
}

func ownUDI(in Input) func() string {
	d := dictionary()
	return func() string {
		r := ops.ParseUDI(d, in.Value, today)
		date := func(o gen.OptDate) string {
			if !o.Set {
				return ""
			}
			return o.Value.Format(time.DateOnly)
		}
		return udiAnswer(udiCase{
			Value: r.Value, Valid: r.Valid, Di: r.Di.Value, Lot: r.Lot.Value, Serial: r.Serial.Value,
			Expiry: date(r.Expiry), ExpiryMonth: r.ExpiryMonth.Value, Manufactured: date(r.Manufactured), Donation: r.Donation.Value,
		})
	}
}

func ownEPC(in Input) func() string {
	d := dictionary()
	return func() string {
		r := ops.ParseEPC(d, in.Value, ops.CanonicalStem, 0, today)
		return ifValid(r.Valid, r.PureIdentity.Value)
	}
}

func ownEPCPlus(in Input) func() string {
	d := dictionary()
	return func() string {
		r := ops.ParseEPC(d, in.Value, ops.CanonicalStem, 0, today)
		return ifValid(r.Valid, r.DigitalLink.Value)
	}
}

func ownGS1EPC(in Input) func() string {
	d := dictionary()
	cp, _ := in.Params["company_prefix_length"].(float64)
	return func() string {
		r := ops.EncodeEPC(d, in.Value, "", 0, int(cp), ops.CanonicalStem, today)
		return ifValid(r.Valid, r.PureIdentity.Value)
	}
}

// intel/rsp-sw-toolkit-im-suite-tagcode v1.2.1 decodes only SGTIN-96 and SGTIN-198.
func intelEPC(v string) string {
	uri, err := intelepc.SGTINToPureURI(v)
	if err != nil {
		return invalid
	}
	return uri
}

// iomz/gosstrak v0.0.0-20260819013107-ac7b683c7c9f: its tdt package decodes SGTIN-96, SSCC-96, GRAI-96 and GIAI-96;
// PC bits 3000 say the bank holds an EPC (toggle bit zero, TDS 2.3 15.2).
var gosstrak = tdt.NewCore()

func gosstrakEPC(v string) string {
	b, err := hex.DecodeString(v)
	if err != nil {
		return invalid
	}
	uri, err := gosstrak.Translate([]byte{0x30, 0x00}, b)
	if err != nil || uri == "" {
		return invalid
	}
	return uri
}

func ownNDEFMessage(v string) string {
	r := ops.ParseNDEF(v, gen.ParseNdefRequestContainerMessage)
	return ifValid(r.Valid, ndefFields(r.Records))
}

func ownNDEFContent(v string) string {
	r := ops.ParseNDEF(v, gen.ParseNdefRequestContainerMessage)
	return ifValid(r.Valid, ndefContent(r.Records))
}

// ZaparooProject/go-pn532 v0.29.0, package ndef: reads records without chunks and the Text and URI payloads.
var pn532TNFs = [...]gen.NdefTnf{
	gen.NdefTnfEmpty, gen.NdefTnfWellKnown, gen.NdefTnfMedia, gen.NdefTnfAbsoluteURI, gen.NdefTnfExternal,
	gen.NdefTnfUnknown,
}

func pn532Records(v string) ([]*pn532.Record, bool) {
	b, err := hex.DecodeString(v)
	if err != nil {
		return nil, false
	}
	var m pn532.Message
	n, err := m.Unmarshal(b)
	if err != nil || n != len(b) {
		return nil, false
	}
	for _, r := range m.Records {
		if int(r.TNF) >= len(pn532TNFs) {
			return nil, false
		}
	}
	return m.Records, true
}

func pn532Message(v string) string {
	recs, ok := pn532Records(v)
	if !ok {
		return invalid
	}
	out := make([]gen.NdefRecord, len(recs))
	for i, r := range recs {
		out[i] = gen.NdefRecord{Tnf: pn532TNFs[r.TNF], Type: r.Type, ID: r.ID, Payload: strings.ToUpper(hex.EncodeToString(r.Payload))}
	}
	return ndefFields(out)
}

func pn532Content(v string) string {
	recs, ok := pn532Records(v)
	if !ok {
		return invalid
	}
	out := make([]gen.NdefRecord, len(recs))
	for i, r := range recs {
		if r.TNF != pn532.TNFWellKnown {
			continue
		}
		switch r.Type {
		case pn532.TextRecordType:
			t, err := pn532.ParseTextRecord(r.Payload)
			if err != nil {
				return invalid
			}
			enc := gen.NdefTextEncodingUtf8
			if t.UTF16 {
				enc = gen.NdefTextEncodingUtf16
			}
			out[i].Text = gen.NewOptNdefText(gen.NdefText{Text: t.Text, Language: gen.NewOptString(t.Language), Encoding: gen.NewOptNdefTextEncoding(enc)})
		case pn532.URIRecordType:
			u, err := pn532.ParseURIRecord(r.Payload)
			if err != nil {
				return invalid
			}
			out[i].URI = gen.NewOptString(u)
		}
	}
	return ndefContent(out)
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}
