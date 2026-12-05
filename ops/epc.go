package ops

import (
	"encoding/hex"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

type epcRead struct {
	form    gen.EpcResultForm
	coding  *coding
	filter  int
	id      epcID
	hasID   bool
	control string
	bits    []byte
	nbits   int
	afi     string
	plus    *plusCoding
	elems   []aiValue
	host    string
}

// ParseEPC reads a value in any EPC form (TDS 2.3); cp, when not 0, splits the GS1 key of an EPC of a coding scheme
// introduced in TDS 2.x into its pure identity URI.
func ParseEPC(d *GS1Dictionary, value, stem string, cp int, today time.Time) gen.EpcResult {
	e, p := readEPC(value)
	return epcResult(d, value, e, p, cp, stem, today)
}

// EncodeEPC writes GS1 AI data or a pure identity URI as an EPC, in coding when it is not "".
func EncodeEPC(d *GS1Dictionary, value, codingName string, filter, cp int, stem string, today time.Time) gen.EpcResult {
	if c := plusByName[codingName]; c != nil {
		e, p := encodePlusValue(d, value, c, filter, stem, today)
		return epcResult(d, value, e, p, cp, stem, today)
	}
	var e epcRead
	var p gen.ValueProblem
	scheme := ""
	c := codingByName[codingName]
	if c != nil {
		scheme = c.scheme
	}
	switch {
	case value == "":
		p = ProblemEmpty
	case strings.HasPrefix(value, "urn:epc:id:"), strings.HasPrefix(value, "urn:epc:class:"):
		e, p = readEPC(value)
		if p == "" && scheme != "" && e.id.scheme != scheme {
			p = ProblemNotEncodable
		}
	default:
		e.form = gen.EpcResultFormGs1
		r := ParseGS1(d, value, stem, today)
		if !r.Valid {
			p = r.Problems[0]
			break
		}
		if e.id, p = epcFromGS1(r.Elements, scheme, cp); p == "" {
			e.hasID = true
		}
	}
	if p == "" && c != nil {
		w, q := encodeBits(c, filter, e.id)
		if q != "" {
			p = q
		} else {
			e.coding, e.filter, e.bits, e.nbits = c, filter, w.words(), len(w.words())*8
		}
	}
	return epcResult(d, value, e, p, cp, stem, today)
}

func epcResult(d *GS1Dictionary, value string, e epcRead, p gen.ValueProblem, cp int, stem string, today time.Time) gen.EpcResult {
	r := gen.EpcResult{Value: value, Problems: []gen.ValueProblem{}}
	if e.form != "" {
		r.Form = gen.NewOptEpcResultForm(e.form)
	}
	if e.bits != nil {
		r.Binary = gen.NewOptString(upperHex(e.bits))
		r.RawURI = gen.NewOptString(rawURI(e))
	}
	if e.plus != nil {
		return plusResult(d, r, e, p, cp, stem, today)
	}
	if p == "" && e.hasID {
		p = checkSGTIN(e.id)
	}
	var gs1 gen.Gs1Result
	if p == "" && e.hasID {
		if data := gs1Of(e.id); data != "" {
			if gs1 = ParseGS1(d, data, stem, today); !gs1.Valid {
				p = gs1.Problems[0]
			}
		}
	}
	if p != "" {
		r.Problems = []gen.ValueProblem{p}
		return r
	}
	r.Valid = true
	r.Scheme = gen.NewOptString(e.id.scheme)
	r.PureIdentity = gen.NewOptString(e.id.uri())
	if e.coding != nil {
		r.Coding = gen.NewOptString(e.coding.name)
		if e.coding.filterBits > 0 {
			r.Filter = gen.NewOptInt(e.filter)
		}
		r.TagURI = gen.NewOptString(tagURI(e))
	}
	if gs1.Valid {
		r.Bracketed, r.ElementString, r.DigitalLink = gs1.Bracketed, gs1.ElementString, gs1.DigitalLink
	}
	return r
}

func tagURI(e epcRead) string {
	var b strings.Builder
	b.WriteString("urn:epc:tag:")
	if e.control != "" {
		b.WriteString(e.control)
		b.WriteByte(':')
	}
	b.WriteString(e.coding.name)
	b.WriteByte(':')
	if e.coding.filterBits > 0 {
		b.WriteString(strconv.Itoa(e.filter))
		b.WriteByte('.')
	}
	e.id.writeBody(&b)
	return b.String()
}

// rawURI is the EPC Raw URI of TDS 2.3 15.2.1.
func rawURI(e epcRead) string {
	var b strings.Builder
	b.WriteString("urn:epc:raw:")
	if e.control != "" {
		b.WriteString(e.control)
		b.WriteByte(':')
	}
	b.WriteString(strconv.Itoa(e.nbits))
	b.WriteByte('.')
	if e.afi != "" {
		b.WriteString("x" + e.afi + ".")
	}
	b.WriteString("x" + upperHex(e.bits[:e.nbits/8]))
	return b.String()
}

func readEPC(v string) (epcRead, gen.ValueProblem) {
	var e epcRead
	switch {
	case v == "":
		return e, ProblemEmpty
	case strings.HasPrefix(v, "urn:epc:id:"), strings.HasPrefix(v, "urn:epc:class:"):
		e.form = gen.EpcResultFormPureIdentity
		rest := strings.TrimPrefix(v, "urn:epc:id:")
		if strings.HasPrefix(v, "urn:epc:class:") {
			e.form, rest = gen.EpcResultFormClassURI, strings.TrimPrefix(v, "urn:epc:class:")
		}
		scheme, body, ok := strings.Cut(rest, ":")
		if !ok || epcSyntaxes[scheme].class != (e.form == gen.EpcResultFormClassURI) {
			return e, ProblemNotEPC
		}
		var p gen.ValueProblem
		e.id, p = readEPCURI(scheme, body)
		e.hasID = p == ""
		return e, p
	case strings.HasPrefix(v, "urn:epc:tag:"):
		e.form = gen.EpcResultFormTagURI
		return readTagURI(v[len("urn:epc:tag:"):])
	case strings.HasPrefix(v, "urn:epc:raw:"):
		e.form = gen.EpcResultFormRawURI
		return readRawURI(v[len("urn:epc:raw:"):])
	}
	e.form = gen.EpcResultFormBinary
	if len(v)%2 == 1 {
		v += "0"
	}
	b, err := hex.DecodeString(v)
	if err != nil {
		e.form = ""
		return e, ProblemNotEPC
	}
	return decodeBank(e, b, len(b)*8)
}

func decodeBank(e epcRead, b []byte, n int) (epcRead, gen.ValueProblem) {
	e.nbits = (n + 15) / 16 * 16
	e.bits = make([]byte, e.nbits/8)
	copy(e.bits, b)
	var p gen.ValueProblem
	if n >= 8 && plusByHeader[e.bits[0]] != nil {
		e.plus = plusByHeader[e.bits[0]]
		e.filter, e.elems, e.host, p = decodePlus(&bitReader{buf: e.bits, n: n, pos: 8}, e.plus)
		return e, p
	}
	e.coding, e.filter, e.id, p = decodeBits(&bitReader{buf: e.bits, n: n})
	e.hasID = p == ""
	return e, p
}

// controlFields reads the control fields of an EPC Tag URI or Raw URI (TDS 2.3 12.2.2, 12.4): each at most once, in
// the order att, umi, xpc; it gives them again without the ones that are zero.
func controlFields(s string) (string, string, bool) {
	if !strings.HasPrefix(s, "[") {
		return "", s, true
	}
	var out strings.Builder
	order := 0
	for strings.HasPrefix(s, "[") {
		end := strings.IndexByte(s, ']')
		if end < 0 {
			return "", "", false
		}
		name, val, ok := strings.Cut(s[1:end], "=")
		s = s[end+1:]
		rank := map[string]int{"att": 1, "umi": 2, "xpc": 3}[name]
		if !ok || rank <= order {
			return "", "", false
		}
		order = rank
		switch name {
		case "umi":
			if val != "0" && val != "1" {
				return "", "", false
			}
			if val == "1" {
				out.WriteString("[umi=1]")
			}
		default:
			digits := map[string]int{"att": 2, "xpc": 4}[name]
			h, isHex := strings.CutPrefix(val, "x")
			if !isHex || len(h) != digits || !inSet(upperHexChars, h) {
				return "", "", false
			}
			if strings.Trim(h, "0") != "" {
				out.WriteString("[" + name + "=x" + h + "]")
			}
		}
	}
	rest, ok := strings.CutPrefix(s, ":")
	return out.String(), rest, ok
}

var upperHexChars = newCharset("0123456789ABCDEF")

func readTagURI(s string) (epcRead, gen.ValueProblem) {
	e := epcRead{form: gen.EpcResultFormTagURI}
	control, rest, ok := controlFields(s)
	if !ok {
		return e, ProblemSyntax
	}
	e.control = control
	name, body, ok := strings.Cut(rest, ":")
	c := codingByName[name]
	if !ok || c == nil {
		return e, ProblemNotEPC
	}
	if c.filterBits > 0 {
		f, b, ok := strings.Cut(body, ".")
		if !ok || !numericComponent(f) {
			return e, ProblemSyntax
		}
		e.filter, _ = strconv.Atoi(f)
		body = b
	}
	id, p := readEPCURI(c.scheme, body)
	if p != "" {
		return e, p
	}
	w, p := encodeBits(c, e.filter, id)
	if p != "" {
		return e, p
	}
	e.coding, e.id, e.hasID = c, id, true
	e.bits = w.words()
	e.nbits = len(e.bits) * 8
	return e, ""
}

// readRawURI reads an EPC Raw URI (TDS 2.3 12.4, 15.1.2); with toggle bit zero its payload is decoded as an EPC.
func readRawURI(s string) (epcRead, gen.ValueProblem) {
	e := epcRead{form: gen.EpcResultFormRawURI}
	control, rest, ok := controlFields(s)
	if !ok {
		return e, ProblemSyntax
	}
	e.control = control
	length, payload, ok := strings.Cut(rest, ".")
	n, err := strconv.Atoi(length)
	if !ok || err != nil || !numericComponent(length) || n == 0 {
		return e, ProblemSyntax
	}
	afi, hexPayload, hasAFI := strings.Cut(strings.TrimPrefix(payload, "x"), ".x")
	var v *big.Int
	switch {
	case hasAFI && strings.HasPrefix(payload, "x"):
		if afi == "" || !inSet(upperHexChars, afi) || len(strings.TrimLeft(afi, "0")) > 2 {
			return e, ProblemSyntax
		}
		v, ok = new(big.Int).SetString("0"+hexPayload, 16)
		ok = ok && inSet(upperHexChars, hexPayload)
		e.afi = strings.Repeat("0", max(0, 2-len(strings.TrimLeft(afi, "0")))) + strings.TrimLeft(afi, "0")
	case strings.HasPrefix(payload, "x"):
		v, ok = new(big.Int).SetString("0"+payload[1:], 16)
		ok = ok && inSet(upperHexChars, payload[1:])
	default:
		v, ok = new(big.Int).SetString(payload, 10)
		ok = ok && numericComponent(payload)
	}
	if !ok || v.BitLen() > n {
		return e, ProblemSyntax
	}
	b := make([]byte, (n+7)/8)
	v.Lsh(v, uint(len(b)*8-n)).FillBytes(b)
	if e.afi != "" {
		e.nbits = (n + 15) / 16 * 16
		e.bits = make([]byte, e.nbits/8)
		copy(e.bits, b)
		return e, ProblemNotEPC
	}
	return decodeBank(e, b, n)
}
