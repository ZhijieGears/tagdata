package ops

import (
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

// The characters of GS3A3Component and the ones written as an escape triplet in EPC URIs: TDS 2.3 section 5 and
// table A-1 (the 82 characters of GS1 General Specifications figure 7.12-1).
const (
	gs3a3Plain   = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz!'()*+,-.:;=_"
	gs3a3Escaped = "\"%&/<>?"
)

var (
	gs3a3PlainChars = charset{0x2fff7f8200000000, 0x7fffffe87fffffe}
	uriEscapedChars = charset{0xd000806c00000000, 0x0}
	cset82Chars     = charset{0xffffffe600000000, 0x7fffffe87fffffe}
	// TDS 2.3 6.3.17: CAGE codes and DODAAC use 0-9 and A-Z without I and O.
	cageChars = charset{0x3ff000000000000, 0x7ff7dfe}
	// TDS 2.3 annex G: the 6-bit characters of CPI component/part references and ADI part and serial numbers.
	sixBitChars = charset{0x3ffa00800000000, 0x7fffffe}
)

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}

func uriText(s string, plain, escapable charset) (string, bool) {
	if strings.IndexByte(s, '%') < 0 {
		return s, inSet(plain, s)
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' {
			if i+2 >= len(s) {
				return "", false
			}
			h, ok1 := unhex(s[i+1])
			l, ok2 := unhex(s[i+2])
			c = h<<4 | l
			if !ok1 || !ok2 || !escapable.has(c) {
				return "", false
			}
			i += 2
		} else if !plain.has(c) {
			return "", false
		}
		b.WriteByte(c)
	}
	return b.String(), true
}

// uriEscapeEPC writes characters in the URI form of TDS 2.3 table A-1 and annex G: the characters that may not
// appear in a URN as %XX.
func uriEscapeEPC(s string) string {
	i := 0
	for i < len(s) && !uriEscapedChars.has(s[i]) {
		i++
	}
	if i == len(s) {
		return s
	}
	var b strings.Builder
	b.WriteString(s[:i])
	for ; i < len(s); i++ {
		if c := s[i]; uriEscapedChars.has(c) {
			b.WriteByte('%')
			b.WriteByte(upperHexDigits[c>>4])
			b.WriteByte(upperHexDigits[c&15])
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

type epcID struct {
	scheme string
	parts  []string
}

// The component grammars of TDS 2.3 sections 5, 6.3 and 6.4, in order: PaddedNumericComponent,
// PaddedNumericComponentOrEmpty, NumericComponent, GS3A3Component, CPRefComponent, ADIComponent,
// ADIExtendedComponent, CAGECodeOrDODAAC, BICURIBody, VesselNumber.
type epcPart uint8

const (
	partPadded epcPart = iota
	partPaddedOrEmpty
	partNumeric
	partGS3A3
	partCPRef
	partADI
	partADISerial
	partCAGE
	partBIC
	partIMO
)

// epcSyntax is the grammar of a pure identity URI body (TDS 2.3 6.3 and 6.4): its components, the maximum number of
// characters of each (0: no maximum), and the total digits of the company prefix and the component after it.
type epcSyntax struct {
	parts             []epcPart
	max               []int
	keyDigits, keyMax int
	class             bool
}

// TDS 2.3 6.3 and 6.4: the component grammar and lengths of each scheme; the maximum lengths of serial and
// reference components are those of the GS1 AIs they stand for (GS1 General Specifications 3.2).
func epcSyntaxesOf() map[string]epcSyntax {
	return map[string]epcSyntax{
		"sgtin": {parts: []epcPart{partPadded, partPadded, partGS3A3}, max: []int{12, 0, 20}, keyDigits: 13},
		"sscc":  {parts: []epcPart{partPadded, partPadded}, max: []int{12, 0}, keyDigits: 17},
		"sgln":  {parts: []epcPart{partPadded, partPaddedOrEmpty, partGS3A3}, max: []int{12, 0, 20}, keyDigits: 12},
		"grai":  {parts: []epcPart{partPadded, partPaddedOrEmpty, partGS3A3}, max: []int{12, 0, 16}, keyDigits: 12},
		"giai":  {parts: []epcPart{partPadded, partGS3A3}, max: []int{12, 0}, keyMax: 30},
		"gsrn":  {parts: []epcPart{partPadded, partPadded}, max: []int{12, 0}, keyDigits: 17},
		"gsrnp": {parts: []epcPart{partPadded, partPadded}, max: []int{12, 0}, keyDigits: 17},
		"gdti":  {parts: []epcPart{partPadded, partPaddedOrEmpty, partGS3A3}, max: []int{12, 0, 17}, keyDigits: 12},
		"cpi":   {parts: []epcPart{partPadded, partCPRef, partNumeric}, max: []int{12, 0, 12}, keyMax: 30},
		"sgcn":  {parts: []epcPart{partPadded, partPaddedOrEmpty, partPadded}, max: []int{12, 0, 12}, keyDigits: 12},
		"ginc":  {parts: []epcPart{partPadded, partGS3A3}, max: []int{12, 0}, keyMax: 30},
		"gsin":  {parts: []epcPart{partPadded, partPadded}, max: []int{12, 0}, keyDigits: 16},
		"itip": {
			parts: []epcPart{partPadded, partPadded, partPadded, partPadded, partGS3A3}, max: []int{12, 0, 2, 2, 20},
			keyDigits: 13,
		},
		"upui":  {parts: []epcPart{partPadded, partPadded, partGS3A3}, max: []int{12, 0, 28}, keyDigits: 13},
		"pgln":  {parts: []epcPart{partPadded, partPaddedOrEmpty}, max: []int{12, 0}, keyDigits: 12},
		"gid":   {parts: []epcPart{partNumeric, partNumeric, partNumeric}, max: []int{0, 0, 0}},
		"usdod": {parts: []epcPart{partCAGE, partNumeric}, max: []int{6, 0}},
		"adi":   {parts: []epcPart{partCAGE, partADI, partADISerial}, max: []int{6, 32, 30}},
		"bic":   {parts: []epcPart{partBIC}, max: []int{11}},
		"imovn": {parts: []epcPart{partIMO}, max: []int{7}},
		"lgtin": {parts: []epcPart{partPadded, partPadded, partGS3A3}, max: []int{12, 0, 20}, keyDigits: 13, class: true},
	}
}

var (
	digitChars = charset{0x3ff000000000000, 0x0}
	// TDS 2.3 section 5 CPRefChar and 6.3.18 ADIChar: "/" and "#" only as escapes.
	cprefPlain = charset{0x3ff200000000000, 0x7fffffe}
	adiEscapes = charset{0x800000000000, 0x0}
	cprefEsc   = charset{0x800800000000, 0x0}
	noChars    = charset{0x0, 0x0}
)

func readEPCURI(scheme, body string) (epcID, gen.ValueProblem) {
	syn, ok := epc.get().syntaxes[scheme]
	if !ok {
		return epcID{}, ProblemNotEPC
	}
	raw := strings.SplitN(body, ".", len(syn.parts))
	if len(raw) != len(syn.parts) {
		return epcID{}, ProblemSyntax
	}
	id := epcID{scheme: scheme, parts: make([]string, len(raw))}
	for i, s := range raw {
		v, ok := readEPCPart(syn.parts[i], s)
		if !ok {
			return epcID{}, ProblemSyntax
		}
		id.parts[i] = v
	}
	return id, checkEPC(id)
}

func readEPCPart(p epcPart, s string) (string, bool) {
	switch p {
	case partPadded:
		return s, s != "" && inSet(digitChars, s)
	case partPaddedOrEmpty:
		return s, inSet(digitChars, s)
	case partNumeric:
		return s, numericComponent(s)
	case partGS3A3:
		v, ok := uriText(s, gs3a3PlainChars, cset82Chars)
		return v, ok && v != ""
	case partCPRef:
		v, ok := uriText(s, cprefPlain, cprefEsc)
		return v, ok && v != ""
	case partADI:
		return uriText(s, cprefPlain, adiEscapes)
	case partADISerial:
		rest, hash := strings.CutPrefix(s, "%23")
		v, ok := uriText(rest, cprefPlain, adiEscapes)
		if hash {
			v = "#" + v
		}
		return v, ok && rest != ""
	case partCAGE:
		return s, (len(s) == 5 || len(s) == 6) && inSet(cageChars, s)
	case partBIC, partIMO:
		return s, true
	}
	return s, false
}

func numericComponent(s string) bool {
	return s != "" && inSet(digitChars, s) && (s[0] != '0' || len(s) == 1)
}

func checkEPC(id epcID) gen.ValueProblem {
	syn := epc.get().syntaxes[id.scheme]
	for i, v := range id.parts {
		if syn.max[i] > 0 && len(v) > syn.max[i] {
			return ProblemLength
		}
	}
	switch id.scheme {
	case "bic":
		return checkBIC(id.parts[0])
	case "imovn":
		return checkIMO(id.parts[0])
	case "gid", "usdod", "adi":
		return ""
	}
	cp := id.parts[0]
	if len(cp) < 6 {
		return ProblemCompanyPrefix
	}
	switch key := len(cp) + len(id.parts[1]); {
	case syn.keyDigits > 0 && key != syn.keyDigits, syn.keyMax > 0 && key > syn.keyMax:
		return ProblemLength
	}
	if id.scheme == "itip" && (len(id.parts[2]) != 2 || len(id.parts[3]) != 2) {
		return ProblemLength
	}
	return ""
}

// TDS 2.3 6.3.19: owner code, category J, U or Z, six digits and the ISO 6346 check digit, which weights the letter
// values (A=10, multiples of 11 skipped) and digits by powers of two and takes the sum modulo 11, 10 read as 0
// (https://en.wikipedia.org/wiki/ISO_6346#Check_digit, the source TDS 6.3.19 cites).
func checkBIC(s string) gen.ValueProblem {
	if len(s) != 11 || !inSet(cageChars, s[:3]) || s[0] > 'Z' || s[0] < 'A' || s[1] < 'A' || s[2] < 'A' ||
		strings.IndexByte("JUZ", s[3]) < 0 || !inSet(digitChars, s[4:]) {
		return ProblemSyntax
	}
	sum := 0
	for i := 0; i < 10; i++ {
		v := int(s[i] - '0')
		if s[i] >= 'A' {
			v = 10 + int(s[i]-'A')
			v += (v - 1) / 10
		}
		sum += v << uint(i)
	}
	if sum%11%10 != int(s[10]-'0') {
		return ProblemChecksum
	}
	return ""
}

// TDS 2.3 6.3.20: seven digits; the last is the check digit, the sum of the first six weighted 7 to 2 modulo 10
// (https://en.wikipedia.org/wiki/IMO_number#Structure).
func checkIMO(s string) gen.ValueProblem {
	if len(s) != 7 || !inSet(digitChars, s) {
		return ProblemSyntax
	}
	sum := 0
	for i := 0; i < 6; i++ {
		sum += int(s[i]-'0') * (7 - i)
	}
	if sum%10 != int(s[6]-'0') {
		return ProblemChecksum
	}
	return ""
}

func (id epcID) uri() string {
	var b strings.Builder
	if epc.get().syntaxes[id.scheme].class {
		b.WriteString("urn:epc:class:")
	} else {
		b.WriteString("urn:epc:id:")
	}
	b.WriteString(id.scheme)
	b.WriteByte(':')
	id.writeBody(&b)
	return b.String()
}

func (id epcID) writeBody(b *strings.Builder) {
	for i, v := range id.parts {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(uriEscapeEPC(v))
	}
}
