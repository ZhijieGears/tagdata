package ops

import (
	"strconv"
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

// The coding methods of TDS 2.3 14.3.1 to 14.3.10 and 14.4.1 to 14.4.10 in order, zero bits, and the 8-bit
// ASCII CAGE or DODAAC of usdod-96 (a 5-character CAGE after a space) as TDS annex E.3 shows it.
type segKind uint8

const (
	segInteger segKind = iota
	segString
	segPartition
	segUnpaddedPart
	segStringPartition
	segNumericString
	segCAGE
	segSixBit
	segSixBitPartition
	segFixedWidth
	segReserved
	segDoDCAGE
)

// partitionTable holds, by partition value, the bits and digits (or maximum characters) of the field after the
// company prefix; the company prefix has 40, 37, 34, 30, 27, 24, 20 bits for 12 to 6 digits (TDS 2.3 14.6).
type partitionTable struct {
	bits, digits [7]int
}

var cpBits = [7]int{40, 37, 34, 30, 27, 24, 20}

// The partition tables of TDS 2.3 14.6: tables 14-16 and 14-42 (SGTIN, ITIP), 14-7, 14-23 and 14-26 (SSCC, GSRN,
// GSRNP), 14-10, 14-29 and 14-39 (SGLN, GDTI, SGCN), 14-19 (GRAI), 14-23 and 14-20 (GIAI-96, GIAI-202), 14-34 and
// 14-35 (CPI-96, CPI-var).
var (
	ptSGTIN   = &partitionTable{[7]int{4, 7, 10, 14, 17, 20, 24}, [7]int{1, 2, 3, 4, 5, 6, 7}}
	ptSSCC    = &partitionTable{[7]int{18, 21, 24, 28, 31, 34, 38}, [7]int{5, 6, 7, 8, 9, 10, 11}}
	ptSGLN    = &partitionTable{[7]int{1, 4, 7, 11, 14, 17, 21}, [7]int{0, 1, 2, 3, 4, 5, 6}}
	ptGRAI    = &partitionTable{[7]int{4, 7, 10, 14, 17, 20, 24}, [7]int{0, 1, 2, 3, 4, 5, 6}}
	ptGIAI96  = &partitionTable{[7]int{42, 45, 48, 52, 55, 58, 62}, [7]int{13, 14, 15, 16, 17, 18, 19}}
	ptGIAI202 = &partitionTable{[7]int{148, 151, 154, 158, 161, 164, 168}, [7]int{18, 19, 20, 21, 22, 23, 24}}
	ptCPI96   = &partitionTable{[7]int{11, 14, 17, 21, 24, 27, 31}, [7]int{3, 4, 5, 6, 7, 8, 9}}
	ptCPIVar  = &partitionTable{[7]int{114, 120, 126, 132, 138, 144, 150}, [7]int{18, 19, 20, 21, 22, 23, 24}}
)

type segment struct {
	kind segKind
	bits int
	pt   *partitionTable
	// segSixBit: the characters allowed, and whether "#" may start it (TDS 2.3 14.6.14.1 notes).
	min, max  int
	hashFirst bool
}

// coding is a binary coding scheme of TDS 2.3 table 14-1 defined before TDS 2.0.
type coding struct {
	name, scheme string
	header       byte
	bits         int
	filterBits   int
	segs         []segment
}

func seg(k segKind, bits int) segment            { return segment{kind: k, bits: bits} }
func part(k segKind, pt *partitionTable) segment { return segment{kind: k, pt: pt} }

// TDS 2.3 table 14-1 and the coding tables of 14.6; usdod-96 as its example in annex E.3 shows it (4-bit filter,
// 48-bit CAGE or DODAAC, 36-bit serial), which the US DoD Suppliers' Passive RFID Information Guide defines.
var codings = []*coding{
	{
		name: "gdti-96", scheme: "gdti", header: 0x2C, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segInteger, 41)},
	},
	{
		name: "gsrn-96", scheme: "gsrn", header: 0x2D, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSSCC), seg(segReserved, 24)},
	},
	{
		name: "gsrnp-96", scheme: "gsrnp", header: 0x2E, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSSCC), seg(segReserved, 24)},
	},
	{
		name: "usdod-96", scheme: "usdod", header: 0x2F, bits: 96, filterBits: 4,
		segs: []segment{seg(segDoDCAGE, 48), seg(segInteger, 36)},
	},
	{
		name: "sgtin-96", scheme: "sgtin", header: 0x30, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSGTIN), seg(segInteger, 38)},
	},
	{
		name: "sscc-96", scheme: "sscc", header: 0x31, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSSCC), seg(segReserved, 24)},
	},
	{
		name: "sgln-96", scheme: "sgln", header: 0x32, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segInteger, 41)},
	},
	{
		name: "grai-96", scheme: "grai", header: 0x33, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptGRAI), seg(segInteger, 38)},
	},
	{
		name: "giai-96", scheme: "giai", header: 0x34, bits: 96, filterBits: 3,
		segs: []segment{part(segUnpaddedPart, ptGIAI96)},
	},
	{
		name: "gid-96", scheme: "gid", header: 0x35, bits: 96,
		segs: []segment{seg(segInteger, 28), seg(segInteger, 24), seg(segInteger, 36)},
	},
	{
		name: "sgtin-198", scheme: "sgtin", header: 0x36, bits: 198, filterBits: 3,
		segs: []segment{part(segPartition, ptSGTIN), seg(segString, 140)},
	},
	{
		name: "grai-170", scheme: "grai", header: 0x37, bits: 170, filterBits: 3,
		segs: []segment{part(segPartition, ptGRAI), seg(segString, 112)},
	},
	{
		name: "giai-202", scheme: "giai", header: 0x38, bits: 202, filterBits: 3,
		segs: []segment{part(segStringPartition, ptGIAI202)},
	},
	{
		name: "sgln-195", scheme: "sgln", header: 0x39, bits: 195, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segString, 140)},
	},
	{
		name: "gdti-113", scheme: "gdti", header: 0x3A, bits: 113, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segNumericString, 58)},
	},
	{name: "adi-var", scheme: "adi", header: 0x3B, filterBits: 6, segs: []segment{
		seg(segCAGE, 36),
		{kind: segSixBit, min: 0, max: 32},
		{kind: segSixBit, min: 1, max: 30, hashFirst: true},
	}},
	{
		name: "cpi-96", scheme: "cpi", header: 0x3C, bits: 96, filterBits: 3,
		segs: []segment{part(segUnpaddedPart, ptCPI96), seg(segInteger, 31)},
	},
	{
		name: "cpi-var", scheme: "cpi", header: 0x3D, filterBits: 3,
		segs: []segment{part(segSixBitPartition, ptCPIVar), seg(segInteger, 40)},
	},
	{
		name: "gdti-174", scheme: "gdti", header: 0x3E, bits: 174, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segString, 119)},
	},
	{
		name: "sgcn-96", scheme: "sgcn", header: 0x3F, bits: 96, filterBits: 3,
		segs: []segment{part(segPartition, ptSGLN), seg(segNumericString, 41)},
	},
	{
		name: "itip-110", scheme: "itip", header: 0x40, bits: 110, filterBits: 3,
		segs: []segment{part(segPartition, ptSGTIN), seg(segFixedWidth, 7), seg(segFixedWidth, 7), seg(segInteger, 38)},
	},
	{
		name: "itip-212", scheme: "itip", header: 0x41, bits: 212, filterBits: 3,
		segs: []segment{part(segPartition, ptSGTIN), seg(segFixedWidth, 7), seg(segFixedWidth, 7), seg(segString, 140)},
	},
}

var (
	codingByHeader [256]*coding
	codingByName   = map[string]*coding{}
)

func init() {
	for _, c := range codings {
		codingByHeader[c.header] = c
		codingByName[c.name] = c
	}
}

// decodeBits reads an EPC binary encoding (TDS 2.3 14.4): the coding scheme, the filter value and the EPC.
func decodeBits(r *bitReader) (*coding, int, epcID, gen.ValueProblem) {
	if r.left() < 8 {
		return nil, 0, epcID{}, ProblemLength
	}
	c := codingByHeader[r.readByte(8)]
	if c == nil {
		return nil, 0, epcID{}, ProblemHeader
	}
	if c.bits > 0 {
		if r.n < c.bits {
			return c, 0, epcID{}, ProblemLength
		}
		r.n = c.bits
	}
	if r.left() < c.filterBits {
		return c, 0, epcID{}, ProblemLength
	}
	filter := r.readInt(c.filterBits)
	id := epcID{scheme: c.scheme}
	for _, s := range c.segs {
		var p gen.ValueProblem
		if id.parts, p = s.decode(r, id.parts); p != "" {
			return c, filter, id, p
		}
	}
	if p := checkEPC(id); p != "" {
		return c, filter, id, p
	}
	return c, filter, id, ""
}

func pow10(n int) uint64 {
	v := uint64(1)
	for ; n > 0; n-- {
		v *= 10
	}
	return v
}

func padDigits(v uint64, n int) string {
	s := strconv.FormatUint(v, 10)
	if len(s) < n {
		s = strings.Repeat("0", n-len(s)) + s
	}
	return s
}

func (s segment) decode(r *bitReader, parts []string) ([]string, gen.ValueProblem) {
	switch s.kind {
	case segInteger:
		if r.left() < s.bits {
			return parts, ProblemLength
		}
		return append(parts, strconv.FormatUint(r.read(s.bits), 10)), ""
	case segString:
		if r.left() < s.bits {
			return parts, ProblemLength
		}
		v, p := readSevenBit(r, s.bits, s.bits/7)
		return append(parts, v), p
	case segPartition, segUnpaddedPart, segStringPartition, segSixBitPartition:
		return s.decodePartition(r, parts)
	case segNumericString:
		if r.left() < s.bits {
			return parts, ProblemLength
		}
		v := strconv.FormatUint(r.read(s.bits), 10)
		if len(v) < 2 || v[0] != '1' {
			return parts, ProblemFormat
		}
		return append(parts, v[1:]), ""
	case segCAGE:
		if r.left() < 36 {
			return parts, ProblemLength
		}
		var b []byte
		for i := 0; i < 6; i++ {
			c := r.readByte(6)
			if i == 0 && c == 0x20 {
				continue
			}
			if c < 0x20 {
				c |= 0x40
			}
			if !cageChars[c] {
				return parts, ProblemCharset
			}
			b = append(b, c)
		}
		return append(parts, string(b)), ""
	case segDoDCAGE:
		if r.left() < 48 {
			return parts, ProblemLength
		}
		var b []byte
		for i := 0; i < 6; i++ {
			c := r.readByte(8)
			if i == 0 && c == ' ' {
				continue
			}
			if !cageChars[c] {
				return parts, ProblemCharset
			}
			b = append(b, c)
		}
		return append(parts, string(b)), ""
	case segSixBit:
		v, p := readSixBit(r, s.max)
		switch {
		case p != "":
			return parts, p
		case len(v) < s.min:
			return parts, ProblemLength
		case strings.IndexByte(v, '#') > 0 || (!s.hashFirst && v != "" && v[0] == '#') || (s.hashFirst && v == "#"):
			return parts, ProblemCharset
		}
		return append(parts, v), ""
	case segFixedWidth:
		if r.left() < s.bits {
			return parts, ProblemLength
		}
		d := fixedWidthDigits(s.bits)
		v := r.read(s.bits)
		if v >= pow10(d) {
			return parts, ProblemRange
		}
		return append(parts, padDigits(v, d)), ""
	case segReserved:
		if r.left() < s.bits {
			return parts, ProblemLength
		}
		if r.read(s.bits) != 0 {
			return parts, ProblemFormat
		}
	}
	return parts, ""
}

// fixedWidthDigits is D = int(b*log(2)/log(10)) of TDS 2.3 14.3.10: the most digits all of whose values fit b bits.
func fixedWidthDigits(bits int) int {
	d := 0
	for pow10(d+1) <= 1<<uint(bits) {
		d++
	}
	return d
}

func (s segment) decodePartition(r *bitReader, parts []string) ([]string, gen.ValueProblem) {
	if r.left() < 3 {
		return parts, ProblemLength
	}
	p := r.readInt(3)
	if p > 6 {
		return parts, ProblemPartition
	}
	cpDigits := 12 - p
	if r.left() < cpBits[p] {
		return parts, ProblemLength
	}
	cp := r.read(cpBits[p])
	if cp >= pow10(cpDigits) {
		return parts, ProblemPartition
	}
	parts = append(parts, padDigits(cp, cpDigits))
	n, k := s.pt.bits[p], s.pt.digits[p]
	if s.kind == segSixBitPartition {
		v, p := readSixBit(r, k)
		if p == "" && v == "" {
			p = ProblemLength
		}
		return append(parts, v), p
	}
	if r.left() < n {
		return parts, ProblemLength
	}
	if s.kind == segStringPartition {
		v, p := readSevenBit(r, n, k)
		return append(parts, v), p
	}
	d := r.read(n)
	switch {
	case s.kind == segUnpaddedPart:
		return append(parts, strconv.FormatUint(d, 10)), ""
	case d >= pow10(k):
		return parts, ProblemPartition
	case k == 0:
		return append(parts, ""), ""
	}
	return append(parts, padDigits(d, k)), ""
}

// readSevenBit reads bits as 7-bit characters of TDS 2.3 table A-1, ended by zero bits: at least one and at most
// max characters.
func readSevenBit(r *bitReader, bits, max int) (string, gen.ValueProblem) {
	var b []byte
	end := r.pos + bits
	for r.pos+7 <= end {
		c := r.readByte(7)
		if c == 0 {
			break
		}
		if !cset82Chars[c] {
			return "", ProblemCharset
		}
		b = append(b, c)
	}
	for r.pos < end {
		if r.read(1) != 0 {
			return "", ProblemFormat
		}
	}
	if len(b) == 0 {
		return "", ProblemLength
	}
	if len(b) > max {
		return "", ProblemLength
	}
	return string(b), ""
}

// readSixBit reads 6-bit characters of TDS 2.3 annex G up to a zero terminator; at most max characters.
func readSixBit(r *bitReader, max int) (string, gen.ValueProblem) {
	var b []byte
	for {
		if r.left() < 6 {
			return "", ProblemLength
		}
		c := r.readByte(6)
		if c == 0 {
			break
		}
		if c < 0x20 {
			c |= 0x40
		}
		if !sixBitChars[c] {
			return "", ProblemCharset
		}
		b = append(b, c)
	}
	if len(b) > max {
		return "", ProblemLength
	}
	return string(b), ""
}

// encodeBits writes an EPC in coding scheme c (TDS 2.3 14.3); the EPC has the grammar of its scheme.
func encodeBits(c *coding, filter int, id epcID) (*bitWriter, gen.ValueProblem) {
	w := &bitWriter{}
	w.writeInt(int(c.header), 8)
	if filter >= 1<<uint(c.filterBits) || (c.filterBits == 0 && filter != 0) {
		return nil, ProblemFilter
	}
	w.writeInt(filter, c.filterBits)
	parts := id.parts
	for _, s := range c.segs {
		var p gen.ValueProblem
		if parts, p = s.encode(w, parts); p != "" {
			return nil, p
		}
	}
	return w, ""
}

func (s segment) encode(w *bitWriter, parts []string) ([]string, gen.ValueProblem) {
	v := ""
	if len(parts) > 0 {
		v = parts[0]
	}
	switch s.kind {
	case segPartition, segUnpaddedPart, segStringPartition, segSixBitPartition:
		return s.encodePartition(w, parts)
	case segReserved:
		w.write(0, s.bits)
		return parts, ""
	case segInteger:
		n, ok := fitsBits(v, s.bits)
		if !ok || !numericComponent(v) {
			return nil, ProblemNotEncodable
		}
		w.write(n, s.bits)
	case segString:
		if len(v) > s.bits/7 {
			return nil, ProblemNotEncodable
		}
		writeSevenBit(w, v, s.bits)
	case segNumericString:
		n, ok := fitsBits("1"+v, s.bits)
		if !ok {
			return nil, ProblemNotEncodable
		}
		w.write(n, s.bits)
	case segCAGE:
		if len(v) == 5 {
			w.write(0x20, 6)
		}
		for i := 0; i < len(v); i++ {
			w.write(uint64(v[i]&0x3F), 6)
		}
	case segDoDCAGE:
		if len(v) == 5 {
			w.write(' ', 8)
		}
		for i := 0; i < len(v); i++ {
			w.write(uint64(v[i]), 8)
		}
	case segSixBit:
		if len(v) < s.min || len(v) > s.max {
			return nil, ProblemNotEncodable
		}
		writeSixBit(w, v)
	case segFixedWidth:
		d := fixedWidthDigits(s.bits)
		n, ok := fitsBits(v, s.bits)
		if !ok || len(v) != d {
			return nil, ProblemNotEncodable
		}
		w.write(n, s.bits)
	}
	return parts[1:], ""
}

func (s segment) encodePartition(w *bitWriter, parts []string) ([]string, gen.ValueProblem) {
	cp, d := parts[0], parts[1]
	p := 12 - len(cp)
	if p < 0 || p > 6 {
		return nil, ProblemPartition
	}
	n, k := s.pt.bits[p], s.pt.digits[p]
	cpv, _ := strconv.ParseUint(cp, 10, 64)
	w.writeInt(p, 3)
	w.write(cpv, cpBits[p])
	if s.kind == segPartition {
		if len(d) != k {
			return nil, ProblemPartition
		}
		dv, _ := strconv.ParseUint("0"+d, 10, 64)
		w.write(dv, n)
		return parts[2:], ""
	}
	if s.kind == segUnpaddedPart {
		dv, ok := fitsBits(d, n)
		if !ok || !numericComponent(d) || (s.pt == ptCPI96 && len(d) > k) {
			return nil, ProblemNotEncodable
		}
		w.write(dv, n)
		return parts[2:], ""
	}
	if len(d) > k {
		return nil, ProblemNotEncodable
	}
	if s.kind == segStringPartition {
		writeSevenBit(w, d, n)
	} else {
		writeSixBit(w, d)
	}
	return parts[2:], ""
}

func fitsBits(v string, bits int) (uint64, bool) {
	if v == "" || !inSet(digitChars, v) {
		return 0, false
	}
	n, err := strconv.ParseUint(v, 10, 64)
	return n, err == nil && (bits == 64 || n < 1<<uint(bits))
}

func writeSevenBit(w *bitWriter, v string, bits int) {
	for i := 0; i < len(v); i++ {
		w.write(uint64(v[i]), 7)
	}
	w.write(0, bits-7*len(v))
}

func writeSixBit(w *bitWriter, v string) {
	for i := 0; i < len(v); i++ {
		w.write(uint64(v[i]&0x3F), 6)
	}
	w.write(0, 6)
}
