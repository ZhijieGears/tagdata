package ops

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

// The encoding methods of TDS 2.3 14.5 that Table F gives a GS1 AI's value.
type aiMethod uint8

const (
	mFixedNumeric aiMethod = iota // Fixed-Length Numeric 14.5.4
	mFixedBits                    // Fixed-Bit-Length Numeric String 14.5.2
	mAlnum                        // Variable-length alphanumeric 14.5.6
	mNumeric                      // Variable-length numeric string without encoding indicator 14.5.13
	mDelimited                    // Delimited/Terminated Numeric 14.5.5
	mDate                         // 6-digit date YYMMDD 14.5.8
	mDateTime                     // 10-digit date+time YYMMDDhhmm 14.5.9
	mDateRange                    // Variable-format date / date range 14.5.10
	mDateTimeVar                  // Variable-precision date+time 14.5.11
	mCountry                      // Country code (ISO 3166-1 alpha-2) 14.5.12
	mBit                          // Single data bit 14.5.7
	mMinus                        // Optional minus sign in 1 bit 14.5.14
	mSequence                     // Sequence indicator 14.5.15
)

// aiComp is one component of a row of Table F (TDS 2.3 15.3): columns b to h (first component) or i to o (second).
type aiComp struct {
	method      aiMethod
	chars, bits int
	li, max     int
}

type aiEncoding struct {
	first, second aiComp
	two           bool
}

func fln(chars int) aiComp       { return aiComp{method: mFixedNumeric, chars: chars, bits: 4 * chars} }
func fbn(chars, bits int) aiComp { return aiComp{method: mFixedBits, chars: chars, bits: bits} }
func vla(li, max int) aiComp     { return aiComp{method: mAlnum, li: li, max: max} }
func vln(li, max int) aiComp     { return aiComp{method: mNumeric, li: li, max: max} }
func one(c aiComp) aiEncoding    { return aiEncoding{first: c} }
func two(a, b aiComp) aiEncoding { return aiEncoding{first: a, second: b, two: true} }

var (
	cDate        = aiComp{method: mDate, chars: 6, bits: 16}
	cDateTime    = aiComp{method: mDateTime, chars: 10, bits: 27}
	cDateRange   = aiComp{method: mDateRange}
	cDateTimeVar = aiComp{method: mDateTimeVar}
	cCountry     = aiComp{method: mCountry, chars: 2, bits: 12}
	cBit         = aiComp{method: mBit, chars: 1, bits: 1}
	cMinus       = aiComp{method: mMinus, max: 1}
	cSequence    = aiComp{method: mSequence, chars: 3, bits: 8}
	cDelimited   = aiComp{method: mDelimited, li: 5, max: 30}
)

// tableF is Table F of TDS 2.3 15.3, rows "from" to "to" (one AI when to is ""). AI 7254 has the maximum 40 of GS1
// TDT 2.2's TDT_TableF.json and of the GS1 General Specifications (an..40); TDS 2.3 prints 30 with a 6-bit length.
var tableF = []struct {
	from, to string
	enc      aiEncoding
}{
	{"00", "", one(fln(18))},
	{"01", "02", one(fln(14))},
	{"10", "", one(vla(5, 20))},
	{"11", "13", one(cDate)},
	{"15", "17", one(cDate)},
	{"20", "", one(fbn(2, 7))},
	{"21", "22", one(vla(5, 20))},
	{"235", "", one(vla(5, 28))},
	{"240", "241", one(vla(5, 30))},
	{"242", "", one(vln(3, 6))},
	{"243", "", one(vla(5, 20))},
	{"250", "251", one(vla(5, 30))},
	{"253", "", two(fln(13), vla(5, 17))},
	{"254", "", one(vla(5, 20))},
	{"255", "", two(fln(13), vln(4, 12))},
	{"30", "", one(vln(4, 8))},
	{"37", "", one(vln(4, 8))},
	{"3900", "3909", one(vln(4, 15))},
	{"3910", "3919", two(fbn(3, 10), vln(4, 15))},
	{"3920", "3929", one(vln(4, 15))},
	{"3930", "3939", two(fbn(3, 10), vln(4, 15))},
	{"3940", "3943", one(fbn(4, 14))},
	{"3950", "3953", one(fbn(6, 20))},
	{"400", "401", one(vla(5, 30))},
	{"402", "", one(fbn(17, 57))},
	{"403", "", one(vla(5, 30))},
	{"410", "417", one(fln(13))},
	{"420", "", one(vla(5, 20))},
	{"421", "", two(fbn(3, 10), vla(4, 9))},
	{"422", "", one(fbn(3, 10))},
	{"423", "", one(vln(4, 15))},
	{"424", "", one(fbn(3, 10))},
	{"425", "", one(vln(4, 15))},
	{"426", "", one(fbn(3, 10))},
	{"427", "", one(vla(2, 3))},
	{"4300", "4301", one(vla(6, 35))},
	{"4302", "4306", one(vla(7, 70))},
	{"4307", "", one(cCountry)},
	{"4308", "", one(vla(5, 30))},
	{"4309", "", one(fbn(20, 67))},
	{"4310", "4311", one(vla(6, 35))},
	{"4312", "4316", one(vla(7, 70))},
	{"4317", "", one(cCountry)},
	{"4318", "", one(vla(5, 20))},
	{"4319", "", one(vla(5, 30))},
	{"4320", "", one(vla(6, 35))},
	{"4321", "4323", one(cBit)},
	{"4324", "4325", one(cDateTime)},
	{"4326", "", one(cDate)},
	{"4330", "4333", two(fbn(6, 20), cMinus)},
	{"7001", "", one(fbn(13, 44))},
	{"7002", "", one(vla(5, 30))},
	{"7003", "", one(cDateTime)},
	{"7004", "", one(vln(3, 4))},
	{"7005", "", one(vla(4, 12))},
	{"7006", "", one(cDate)},
	{"7007", "", one(cDateRange)},
	{"7008", "", one(vla(2, 3))},
	{"7009", "", one(vla(4, 10))},
	{"7010", "", one(vla(2, 2))},
	{"7011", "", one(cDateTimeVar)},
	{"7020", "7022", one(vla(5, 20))},
	{"7023", "", one(cDelimited)},
	{"7030", "7039", two(fbn(3, 10), vla(5, 27))},
	{"7040", "7041", one(vla(3, 4))},
	{"710", "716", one(vla(5, 20))},
	{"7230", "7239", one(vla(5, 30))},
	{"7240", "", one(vla(5, 20))},
	{"7241", "", one(fln(2))},
	{"7242", "", one(vla(5, 25))},
	{"7250", "", one(fbn(8, 27))},
	{"7251", "", one(fbn(12, 40))},
	{"7252", "", one(fbn(1, 4))},
	{"7253", "7254", one(vla(6, 40))},
	{"7255", "", one(vla(4, 10))},
	{"7256", "", one(vla(7, 90))},
	{"7257", "", one(vla(7, 70))},
	{"7258", "", one(cSequence)},
	{"7259", "", one(vla(6, 40))},
	{"8001", "", one(fbn(14, 47))},
	{"8002", "", one(vla(5, 20))},
	{"8003", "", two(fln(14), vla(5, 16))},
	{"8004", "", one(cDelimited)},
	{"8005", "", one(fbn(6, 20))},
	{"8006", "", one(fln(18))},
	{"8007", "", one(vla(5, 24))},
	{"8008", "", one(cDateTimeVar)},
	{"8009", "", one(vla(6, 50))},
	{"8010", "", one(cDelimited)},
	{"8011", "", one(vln(4, 12))},
	{"8012", "", one(vla(5, 20))},
	{"8013", "", one(vla(5, 25))},
	{"8017", "8018", one(fln(18))},
	{"8019", "", one(vln(4, 10))},
	{"8020", "", one(vla(5, 25))},
	{"8026", "", one(fln(18))},
	{"8030", "", one(vla(7, 90))},
	{"8110", "", one(vla(7, 70))},
	{"8111", "", one(fbn(4, 14))},
	{"8112", "", one(vla(7, 70))},
	{"8200", "", one(vla(7, 70))},
	{"90", "", one(vla(5, 30))},
	{"91", "99", one(vla(7, 90))},
}

// The trade measures of Table F (TDS 2.3 15.3), 3nn0 to 3nn5 for each prefix 3nn here, are all Fixed-Bit-Length Numeric of 6
// digits in 20 bits.
var tradeMeasures = [][2]int{{310, 316}, {320, 329}, {330, 337}, {340, 349}, {350, 357}, {360, 369}}

// tableK gives, by the first two digits of an AI, its length (TDS 2.3 15.3 Table K); 0 where no AI starts so.
var tableK = [100]int8{
	0: 2, 1: 2, 2: 2, 10: 2, 11: 2, 12: 2, 13: 2, 15: 2, 16: 2, 17: 2, 20: 2, 21: 2, 22: 2, 30: 2, 37: 2,
	90: 2, 91: 2, 92: 2, 93: 2, 94: 2, 95: 2, 96: 2, 97: 2, 98: 2, 99: 2,
	23: 3, 24: 3, 25: 3, 40: 3, 41: 3, 42: 3, 71: 3,
	31: 4, 32: 4, 33: 4, 34: 4, 35: 4, 36: 4, 39: 4, 43: 4, 70: 4, 72: 4, 80: 4, 81: 4, 82: 4,
}

// intBits[L] is the bits of an L-digit number in the integer encoding: ceiling(L*log(10)/log(2)) (TDS 2.3 Table B);
// TestIntBits checks it.
var intBits = [100]int{
	0, 4, 7, 10, 14, 17, 20, 24, 27, 30, 34, 37, 40, 44, 47, 50, 54, 57, 60, 64, 67, 70, 74, 77, 80, 84, 87, 90, 94,
	97, 100, 103, 107, 110, 113, 117, 120, 123, 127, 130, 133, 137, 140, 143, 147, 150, 153, 157, 160, 163, 167, 170,
	173, 177, 180, 183, 187, 190, 193, 196, 200, 203, 206, 210, 213, 216, 220, 223, 226, 230, 233, 236, 240, 243, 246,
	250, 253, 256, 260, 263, 266, 270, 273, 276, 280, 283, 286, 290, 293, 296, 299, 303, 306, 309, 313, 316, 319, 323,
	326, 329,
}

// aiEncodingsOf expands Table F and the trade measures to each AI's encoding (TDS 2.3 15.3).
func aiEncodingsOf() map[string]aiEncoding {
	out := map[string]aiEncoding{}
	for _, row := range tableF {
		if row.to == "" {
			out[row.from] = row.enc
			continue
		}
		lo, _ := strconv.Atoi(row.from)
		hi, _ := strconv.Atoi(row.to)
		for n := lo; n <= hi; n++ {
			ai := strconv.Itoa(n)
			out[strings.Repeat("0", len(row.from)-len(ai))+ai] = row.enc
		}
	}
	for _, r := range tradeMeasures {
		for n := r[0]; n <= r[1]; n++ {
			for d := 0; d <= 5; d++ {
				out[strconv.Itoa(n*10+d)] = one(fbn(6, 20))
			}
		}
	}
	return out
}

func atoi2(s string) int { return int(s[0]-'0')*10 + int(s[1]-'0') }

// aiValue is one GS1 AI and its value.
type aiValue struct{ ai, value string }

// The character sets of TDS 2.3 14.5.6 Table E and 14.5.16.
var (
	upperHexSet = charset{0x3ff000000000000, 0x7e}
	lowerHexSet = charset{0x3ff000000000000, 0x7e00000000}
	base64Set   = charset{0x3ff200000000000, 0x7fffffe87fffffe}
	urn40Set    = charset{0x7ff600000000000, 0x7fffffe}
	// The 7-bit ASCII method takes GS1 character sets 82 and 39 (GS1 General Specifications figures 7.11-1, 7.11-2).
	ascii7Set = charset{0xffffffee00000000, 0x7fffffe87fffffe}
)

// Table 14-7 (file-safe URI-safe base 64) and Table 14-8 (URN Code 40, index 0 is the pad character).
const (
	base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	urn40Alphabet  = "\x00ABCDEFGHIJKLMNOPQRSTUVWXYZ-.:0123456789"
)

// encodeAI writes the value of ai by Table F (TDS 2.3 15.3).
func encodeAI(w *bitWriter, ai, v string) gen.ValueProblem {
	enc, ok := epc.get().aiEncodings[ai]
	if !ok {
		return ProblemNotEncodable
	}
	if !enc.two {
		return encodeComp(w, enc.first, v)
	}
	n := enc.first.chars
	if len(v) < n {
		return ProblemLength
	}
	if p := encodeComp(w, enc.first, v[:n]); p != "" {
		return p
	}
	return encodeComp(w, enc.second, v[n:])
}

// decodeAI reads the value of ai by Table F (TDS 2.3 15.3).
func decodeAI(r *bitReader, ai string) (string, gen.ValueProblem) {
	enc, ok := epc.get().aiEncodings[ai]
	if !ok {
		return "", ProblemUnknownAI
	}
	v, p := decodeComp(r, enc.first)
	if p != "" || !enc.two {
		return v, p
	}
	v2, p := decodeComp(r, enc.second)
	return v + v2, p
}

func encodeComp(w *bitWriter, c aiComp, v string) gen.ValueProblem {
	switch c.method {
	case mFixedNumeric:
		if len(v) != c.chars || !inSet(digitChars, v) {
			return ProblemNotEncodable
		}
		for i := 0; i < len(v); i++ {
			w.writeInt(int(v[i]-'0'), 4)
		}
	case mFixedBits:
		if len(v) != c.chars || !inSet(digitChars, v) {
			return ProblemNotEncodable
		}
		writeDecimal(w, v, c.bits)
	case mAlnum:
		return encodeAlnum(w, v, c)
	case mNumeric:
		if len(v) > c.max || !inSet(digitChars, v) {
			return ProblemNotEncodable
		}
		w.writeInt(len(v), c.li)
		writeDecimal(w, v, intBits[len(v)])
	case mDelimited:
		n := 0
		for n < len(v) && isDigit(v[n]) {
			n++
		}
		if len(v) > c.max {
			return ProblemNotEncodable
		}
		for i := 0; i < n; i++ {
			w.writeInt(int(v[i]-'0'), 4)
		}
		if n == len(v) {
			w.writeInt(0xF, 4)
			return ""
		}
		w.writeInt(0xE, 4)
		return encodeAlnum(w, v[n:], c)
	case mDate:
		return writeDate(w, v)
	case mDateTime:
		if len(v) != 10 {
			return ProblemNotEncodable
		}
		if p := writeDate(w, v[:6]); p != "" {
			return p
		}
		return writeTime(w, v[6:])
	case mDateRange:
		switch len(v) {
		case 6:
			w.bit(false)
			return writeDate(w, v)
		case 12:
			w.bit(true)
			if p := writeDate(w, v[:6]); p != "" {
				return p
			}
			return writeDate(w, v[6:])
		}
		return ProblemNotEncodable
	case mDateTimeVar:
		format := map[int]int{8: 0, 10: 1, 12: 2, 6: 3}
		f, ok := format[len(v)]
		if !ok {
			return ProblemNotEncodable
		}
		w.writeInt(f, 2)
		if p := writeDate(w, v[:6]); p != "" {
			return p
		}
		return writeTime(w, v[6:])
	case mCountry:
		if len(v) != 2 || v[0] < 'A' || v[0] > 'Z' || v[1] < 'A' || v[1] > 'Z' {
			return ProblemNotEncodable
		}
		w.writeInt(int(v[0]-'A'), 6)
		w.writeInt(int(v[1]-'A'), 6)
	case mBit:
		if v != "0" && v != "1" {
			return ProblemNotEncodable
		}
		w.bit(v == "1")
	case mMinus:
		if v != "" && v != "-" {
			return ProblemNotEncodable
		}
		w.bit(v == "-")
	case mSequence:
		if len(v) != 3 || v[1] != '/' || v[0] < '1' || v[0] > '9' || v[2] < '1' || v[2] > '9' {
			return ProblemNotEncodable
		}
		w.writeInt(int(v[0]-'0'), 4)
		w.writeInt(int(v[2]-'0'), 4)
	}
	return ""
}

func decodeComp(r *bitReader, c aiComp) (string, gen.ValueProblem) {
	switch c.method {
	case mFixedNumeric:
		return readNibbleDigits(r, c.chars)
	case mFixedBits:
		return readDecimal(r, c.bits, c.chars)
	case mAlnum:
		return decodeAlnum(r, c)
	case mNumeric:
		if r.left() < c.li {
			return "", ProblemLength
		}
		l := r.readInt(c.li)
		if l > c.max {
			return "", ProblemLength
		}
		return readDecimal(r, intBits[l], l)
	case mDelimited:
		var b strings.Builder
		for {
			if r.left() < 4 {
				return "", ProblemLength
			}
			switch d := r.readByte(4); {
			case d <= 9:
				b.WriteByte('0' + d)
			case d == 0xF:
				return b.String(), ""
			case d == 0xE:
				rest, p := decodeAlnum(r, c)
				if p == "" && b.Len()+len(rest) > c.max {
					p = ProblemLength
				}
				return b.String() + rest, p
			default:
				return "", ProblemCharset
			}
		}
	case mDate:
		return readDate(r)
	case mDateTime:
		d, p := readDate(r)
		if p != "" {
			return "", p
		}
		t, p := readTime(r, 4)
		return d + t, p
	case mDateRange:
		if r.left() < 1 {
			return "", ProblemLength
		}
		isRange := r.readInt(1) == 1
		d, p := readDate(r)
		if p != "" || !isRange {
			return d, p
		}
		d2, p := readDate(r)
		return d + d2, p
	case mDateTimeVar:
		if r.left() < 2 {
			return "", ProblemLength
		}
		f := r.readInt(2)
		d, p := readDate(r)
		if p != "" || f == 3 {
			return d, p
		}
		t, p := readTime(r, 2+2*f)
		return d + t, p
	case mCountry:
		if r.left() < 12 {
			return "", ProblemLength
		}
		a, b := r.readByte(6), r.readByte(6)
		if a > 25 || b > 25 {
			return "", ProblemCharset
		}
		return string([]byte{'A' + a, 'A' + b}), ""
	case mBit:
		if r.left() < 1 {
			return "", ProblemLength
		}
		return strconv.Itoa(r.readInt(1)), ""
	case mMinus:
		if r.left() < 1 {
			return "", ProblemLength
		}
		if r.readInt(1) == 1 {
			return "-", ""
		}
		return "", ""
	case mSequence:
		if r.left() < 8 {
			return "", ProblemLength
		}
		n, m := r.readInt(4), r.readInt(4)
		if n < 1 || n > 9 || m < 1 || m > 9 {
			return "", ProblemRange
		}
		return strconv.Itoa(n) + "/" + strconv.Itoa(m), ""
	}
	return "", ""
}

// encodeAlnum is the Variable-length alphanumeric method (TDS 2.3 14.5.6): the encoding of the decision tree of
// figure 14-5, which takes file-safe base 64 instead of URN Code 40 only when it needs fewer bits.
func encodeAlnum(w *bitWriter, v string, c aiComp) gen.ValueProblem {
	l := len(v)
	if l > c.max || l >= 1<<uint(c.li) {
		return ProblemNotEncodable
	}
	indicator := 4
	switch {
	case inSet(digitChars, v):
		indicator = 0
	case inSet(upperHexSet, v):
		indicator = 1
	case inSet(lowerHexSet, v):
		indicator = 2
	case inSet(urn40Set, v):
		indicator = 5
		if inSet(base64Set, v) && 6*l < 16*((l+2)/3) {
			indicator = 3
		}
	case inSet(base64Set, v):
		indicator = 3
	case !inSet(ascii7Set, v):
		return ProblemNotEncodable
	}
	w.writeInt(indicator, 3)
	w.writeInt(l, c.li)
	switch indicator {
	case 0:
		writeDecimal(w, v, intBits[l])
	case 1, 2:
		for i := 0; i < l; i++ {
			d, _ := unhex(v[i])
			w.writeInt(int(d), 4)
		}
	case 3:
		for i := 0; i < l; i++ {
			w.writeInt(strings.IndexByte(base64Alphabet, v[i]), 6)
		}
	case 4:
		for i := 0; i < l; i++ {
			w.writeInt(int(v[i]), 7)
		}
	case 5:
		writeURN40(w, v)
	}
	return ""
}

func writeURN40(w *bitWriter, v string) {
	for i := 0; i < len(v); i += 3 {
		var idx [3]int
		for j := 0; j < 3 && i+j < len(v); j++ {
			idx[j] = strings.IndexByte(urn40Alphabet, v[i+j])
		}
		w.writeInt(1600*idx[0]+40*idx[1]+idx[2]+1, 16)
	}
}

// readURN40 reads l characters in URN Code 40 (TDS 2.3 14.5.6.5.2): pad characters only after the last one.
func readURN40(r *bitReader, l int) (string, gen.ValueProblem) {
	if r.left() < 16*((l+2)/3) {
		return "", ProblemLength
	}
	b := make([]byte, 0, l)
	for i := 0; i < l; i += 3 {
		v := r.readInt(16) - 1
		idx := [3]int{v / 1600, v / 40 % 40, v % 40}
		if v < 0 || idx[0] >= 40 {
			return "", ProblemCharset
		}
		for j, x := range idx {
			if (x == 0) != (i+j >= l) {
				return "", ProblemCharset
			}
			if x != 0 {
				b = append(b, urn40Alphabet[x])
			}
		}
	}
	return string(b), ""
}

func decodeAlnum(r *bitReader, c aiComp) (string, gen.ValueProblem) {
	if r.left() < 3+c.li {
		return "", ProblemLength
	}
	indicator := r.readInt(3)
	l := r.readInt(c.li)
	if l > c.max {
		return "", ProblemLength
	}
	var per int
	switch indicator {
	case 0:
		return readDecimal(r, intBits[l], l)
	case 5:
		return readURN40(r, l)
	case 1, 2:
		per = 4
	case 3:
		per = 6
	case 4:
		per = 7
	default:
		return "", ProblemCode
	}
	if r.left() < per*l {
		return "", ProblemLength
	}
	b := make([]byte, l)
	for i := range b {
		x := r.readByte(per)
		switch indicator {
		case 1:
			b[i] = upperHexDigits[x]
		case 2:
			b[i] = "0123456789abcdef"[x]
		case 3:
			b[i] = base64Alphabet[x]
		case 4:
			if !ascii7Set.has(x) {
				return "", ProblemCharset
			}
			b[i] = x
		}
	}
	return string(b), ""
}

func writeDecimal(w *bitWriter, v string, bits int) {
	if len(v) <= 19 {
		n, _ := strconv.ParseUint("0"+v, 10, 64)
		w.write(n, bits)
		return
	}
	n, _ := new(big.Int).SetString(v, 10)
	for i := bits - 1; i >= 0; i-- {
		w.bit(n.Bit(i) == 1)
	}
}

func readDecimal(r *bitReader, bits, digits int) (string, gen.ValueProblem) {
	if r.left() < bits {
		return "", ProblemLength
	}
	if bits <= 64 {
		v := r.read(bits)
		if digits < 20 && v >= pow10(digits) {
			return "", ProblemRange
		}
		if digits == 0 {
			return "", ""
		}
		return padDigits(v, digits), ""
	}
	n := new(big.Int)
	for i := 0; i < bits; i++ {
		n.Lsh(n, 1)
		if r.readInt(1) == 1 {
			n.SetBit(n, 0, 1)
		}
	}
	s := n.String()
	if len(s) > digits {
		return "", ProblemRange
	}
	return strings.Repeat("0", digits-len(s)) + s, ""
}

func readNibbleDigits(r *bitReader, n int) (string, gen.ValueProblem) {
	if r.left() < 4*n {
		return "", ProblemLength
	}
	b := make([]byte, n)
	for i := range b {
		d := r.readByte(4)
		if d > 9 {
			return "", ProblemCharset
		}
		b[i] = '0' + d
	}
	return string(b), ""
}

var monthDays = [13]int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// writeDate writes YYMMDD in 16 bits (TDS 2.3 14.5.8): month 01 to 12, day 00 to the month's days.
func writeDate(w *bitWriter, v string) gen.ValueProblem {
	if len(v) != 6 || !inSet(digitChars, v) {
		return ProblemNotEncodable
	}
	y, m, d := atoi2(v), atoi2(v[2:]), atoi2(v[4:])
	if m < 1 || m > 12 || d > monthDays[m] {
		return ProblemDate
	}
	w.writeInt(y, 7)
	w.writeInt(m, 4)
	w.writeInt(d, 5)
	return ""
}

func readDate(r *bitReader) (string, gen.ValueProblem) {
	if r.left() < 16 {
		return "", ProblemLength
	}
	y, m, d := r.readInt(7), r.readInt(4), r.readInt(5)
	if y > 99 || m < 1 || m > 12 || d > monthDays[m] {
		return "", ProblemDate
	}
	return pad2(y) + pad2(m) + pad2(d), ""
}

// writeTime writes hh, hhmm or hhmmss in 5, 11 or 17 bits (TDS 2.3 14.5.9, 14.5.11): hh 00 to 24, mm and ss 00 to
// 59, nothing after 24 but zeros.
func writeTime(w *bitWriter, v string) gen.ValueProblem {
	if !inSet(digitChars, v) {
		return ProblemNotEncodable
	}
	for i := 0; i < len(v); i += 2 {
		n := atoi2(v[i:])
		if (i == 0 && n > 24) || (i > 0 && (n > 59 || (atoi2(v) == 24 && n != 0))) {
			return ProblemTime
		}
		if i == 0 {
			w.writeInt(n, 5)
		} else {
			w.writeInt(n, 6)
		}
	}
	return ""
}

func readTime(r *bitReader, digits int) (string, gen.ValueProblem) {
	if r.left() < 5+6*(digits/2-1) {
		return "", ProblemLength
	}
	var b strings.Builder
	h := r.readInt(5)
	if h > 24 {
		return "", ProblemTime
	}
	b.WriteString(pad2(h))
	for i := 2; i < digits; i += 2 {
		n := r.readInt(6)
		if n > 59 || (h == 24 && n != 0) {
			return "", ProblemTime
		}
		b.WriteString(pad2(n))
	}
	return b.String(), ""
}

func pad2(n int) string { return string([]byte{decimalDigits[n/10], decimalDigits[n%10]}) }

const decimalDigits = "0123456789"
