package ops

import (
	"strings"

	"github.com/biter777/countries"

	"github.com/ZhijieGears/tagdata/gen"
)

// The linters follow the GS1 Barcode Syntax Tests as the GS1 Barcode Syntax Engine 1.4.1 implements them
// (src/c-lib/syntax/lint_*.c): the same checks in the same order, each failure at the same position.

type lintErr struct {
	problem gen.ValueProblem
	pos, n  int
}

func fail(p gen.ValueProblem, pos, n int) *lintErr { return &lintErr{p, pos, n} }

type gs1Linter func(d *GS1Dictionary, s string) *lintErr

// gs1Linters gives the linter of each name in the GS1 Barcode Syntax Dictionary 2026-01-27; the dictionary resolves
// them when it is built.
func gs1Linters() map[string]gs1Linter {
	return map[string]gs1Linter{
		"couponcode": lintCouponCode, "couponposoffer": lintCouponPosOffer,
		"csum": lintCsum, "csumalpha": lintCsumAlpha, "gcppos1": lintGcpPos1, "gcppos2": lintGcpPos2,
		"hasnondigit": lintHasNonDigit, "hh": lintHH, "hhmi": lintHHMI, "hyphen": lintHyphen, "iban": lintIban,
		"importeridx": lintImporterIdx, "iso3166": lintISO3166, "iso3166999": lintISO3166999,
		"iso3166alpha2": lintISO3166Alpha2, "iso4217": lintISO4217, "iso5218": lintISO5218,
		"latitude": lintLatitude, "longitude": lintLongitude, "mediatype": lintMediaType, "mi": lintMI,
		"nonzero": lintNonZero, "nozeroprefix": lintNoZeroPrefix, "packagetype": lintPackageType,
		"pcenc": lintPcenc, "pieceoftotal": lintPieceOfTotal, "posinseqslash": lintPosInSeqSlash,
		"ss": lintSS, "winding": lintWinding, "yesno": lintYesNo, "yymmd0": lintYYMMD0, "yymmdd": lintYYMMDD,
		"yyyymmd0": lintYYYYMMD0, "yyyymmdd": lintYYYYMMDD, "zero": lintZero,
	}
}

// GS1 General Specifications figure 7.11-1 (character set 82), 7.11-2 (39) and 7.11-3 (64, base64url).
const (
	cset82 = "!\"%&'()*+,-./0123456789:;<=>?ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"
	cset39 = "#-/0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	cset64 = "-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"
	cset32 = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// charset is a set of ASCII bytes as a 128-bit mask. The sets are literals, so nothing is built at package init
// (launchpad docs/platform/performance.md section 2); TestCharsetsHoldTheirCharacters checks each against its characters.
type charset [2]uint64

func (c charset) has(b byte) bool { return b < 128 && c[b>>6]&(1<<(b&63)) != 0 }

var (
	cset39Set = charset{0x3ffa00800000000, 0x7fffffe}
	cset64Set = charset{0x3ff200000000000, 0x7fffffe87fffffe}
)

func lintCharset(set charset, s string) *lintErr {
	for i := 0; i < len(s); i++ {
		if !set.has(s[i]) {
			return fail(ProblemCharset, i, 1)
		}
	}
	return nil
}

func lintNumeric(s string) *lintErr { return lintCharset(digitChars, s) }

func lintCset82(s string) *lintErr { return lintCharset(cset82Chars, s) }

func lintCset39(s string) *lintErr { return lintCharset(cset39Set, s) }

func lintCset64(s string) *lintErr {
	pads := 0
	for pads < len(s) && s[len(s)-pads-1] == '=' {
		pads++
	}
	if pads > 2 || (pads > 0 && len(s)%3 != 0) {
		return fail(ProblemCharset, len(s)-pads, pads)
	}
	return lintCharset(cset64Set, s[:len(s)-pads])
}

func csetLinter(cset byte) func(string) *lintErr {
	switch cset {
	case 'N':
		return lintNumeric
	case 'Y':
		return lintCset39
	case 'Z':
		return lintCset64
	}
	return lintCset82
}

func gs1CheckDigit(s string) byte { return gs1CheckOf(s[:len(s)-1]) }

// gs1CheckOf is the GS1 mod 10 check digit that follows the digits (GS1 General Specifications 7.9.1).
func gs1CheckOf(s string) byte {
	sum, w := 0, 3
	for i := len(s) - 1; i >= 0; i-- {
		sum += w * int(s[i]-'0')
		w = 4 - w
	}
	return byte('0' + (10-sum%10)%10)
}

func lintCsum(_ *GS1Dictionary, s string) *lintErr {
	if s == "" {
		return fail(ProblemLength, 0, 0)
	}
	if e := lintNumeric(s); e != nil {
		return e
	}
	if gs1CheckDigit(s) != s[len(s)-1] {
		return fail(ProblemChecksum, len(s)-1, 1)
	}
	return nil
}

// GS1 General Specifications 7.9.5: the check character pair over the characters of set 82, weighted by primes.
var csumPrimes = []int{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89,
	97, 101, 103, 107, 109, 113, 127, 131, 137, 139, 149, 151, 157, 163, 167, 173, 179, 181, 191, 193, 197, 199, 211,
	223, 227, 229, 233, 239, 241, 251, 257, 263, 269, 271, 277, 281, 283, 293, 307, 311, 313, 317, 331, 337, 347,
	349, 353, 359, 367, 373, 379, 383, 389, 397, 401, 409, 419, 421, 431, 433, 439, 443, 449, 457, 461, 463, 467,
	479, 487, 491, 499, 503, 509,
}

func lintCsumAlpha(_ *GS1Dictionary, s string) *lintErr {
	if len(s) > len(csumPrimes)+2 {
		return fail(ProblemLength, 0, len(s))
	}
	if len(s) < 2 {
		return fail(ProblemLength, 0, len(s))
	}
	sum := 0
	for i := 0; i < len(s)-2; i++ {
		w := strings.IndexByte(cset82, s[i])
		if w < 0 {
			return fail(ProblemCharset, i, 1)
		}
		sum += w * csumPrimes[len(s)-3-i]
	}
	sum %= 1021
	if s[len(s)-2] != cset32[sum>>5] || s[len(s)-1] != cset32[sum&31] {
		return fail(ProblemChecksum, len(s)-2, 2)
	}
	return nil
}

// The shortest GS1 Company Prefix has four digits (GS1 Barcode Syntax Engine 1.4.1, lint_gcppos1.c).
const gcpMinLength = 4

func lintGcpPos1(_ *GS1Dictionary, s string) *lintErr {
	if len(s) < gcpMinLength {
		return fail(ProblemCompanyPrefix, 0, len(s))
	}
	for i := 0; i < gcpMinLength; i++ {
		if !isDigit(s[i]) {
			return fail(ProblemCompanyPrefix, i, 1)
		}
	}
	return nil
}

func lintGcpPos2(d *GS1Dictionary, s string) *lintErr {
	if len(s) < 2 {
		return fail(ProblemCompanyPrefix, 0, len(s))
	}
	if e := lintGcpPos1(d, s[1:]); e != nil {
		e.pos++
		return e
	}
	return nil
}

func lintHasNonDigit(_ *GS1Dictionary, s string) *lintErr {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return nil
		}
	}
	return fail(ProblemCharset, 0, len(s))
}

func twoDigits(s string, maxValue int, p gen.ValueProblem) *lintErr {
	if len(s) != 2 {
		return fail(ProblemLength, 0, len(s))
	}
	if e := lintNumeric(s); e != nil {
		return e
	}
	if int(s[0]-'0')*10+int(s[1]-'0') > maxValue {
		return fail(p, 0, 2)
	}
	return nil
}

func lintHH(_ *GS1Dictionary, s string) *lintErr { return twoDigits(s, 23, ProblemTime) }
func lintMI(_ *GS1Dictionary, s string) *lintErr { return twoDigits(s, 59, ProblemTime) }
func lintSS(_ *GS1Dictionary, s string) *lintErr { return twoDigits(s, 59, ProblemTime) }

func lintHHMI(d *GS1Dictionary, s string) *lintErr {
	if len(s) != 4 {
		return fail(ProblemLength, 0, len(s))
	}
	if e := lintHH(d, s[:2]); e != nil {
		return e
	}
	if e := lintMI(d, s[2:]); e != nil {
		e.pos += 2
		return e
	}
	return nil
}

func lintHyphen(_ *GS1Dictionary, s string) *lintErr {
	if s == "" || strings.Trim(s, "-") != "" {
		return fail(ProblemCharset, 0, len(s))
	}
	return nil
}

func lintIban(d *GS1Dictionary, s string) *lintErr {
	if len(s) < 4 {
		return fail(ProblemLength, 0, len(s))
	}
	if lintISO3166Alpha2(d, s[:2]) != nil {
		return fail(ProblemCode, 0, 2)
	}
	if len(s) > 34 || len(s) <= 10 {
		return fail(ProblemLength, 0, len(s))
	}
	sum := 0
	for i := 4; i < len(s)+4; i++ {
		at := i % len(s)
		c := s[at]
		var v int
		switch {
		case isDigit(c):
			v = int(c - '0')
			sum = sum*10 + v
		case c >= 'A' && c <= 'Z':
			v = int(c-'A') + 10
			sum = sum*100 + v
		default:
			return fail(ProblemCharset, at, 1)
		}
		sum %= 97
	}
	if sum != 1 {
		return fail(ProblemChecksum, 2, 2)
	}
	return nil
}

func lintImporterIdx(_ *GS1Dictionary, s string) *lintErr {
	if len(s) != 1 {
		return fail(ProblemLength, 0, len(s))
	}
	return lintCharset(cset64Set, s)
}

func numeric3(s string) (int, bool) {
	if len(s) != 3 || !allDigits(s) {
		return 0, false
	}
	return int(s[0]-'0')*100 + int(s[1]-'0')*10 + int(s[2]-'0'), true
}

// ISO 3166-1 codes come from github.com/biter777/countries v1.7.5 and ISO 4217 codes from the constant in currency.go,
// not from the lists in the GS1 Barcode Syntax Engine 1.4.1. Validating with the codes does not reproduce ISO's
// tables: launchpad withholds only the names and the full tables (launchpad docs/platform/gears.md section 3.3).
func countryAssigned(c countries.CountryCode) bool {
	a := c.Alpha2()
	return c.IsValid() && len(a) == 2 && a[0] >= 'A' && a[0] <= 'Z' && a[1] >= 'A' && a[1] <= 'Z'
}

func lintISO3166(_ *GS1Dictionary, s string) *lintErr {
	if n, ok := numeric3(s); ok && countryAssigned(countries.ByNumeric(n)) {
		return nil
	}
	return fail(ProblemCode, 0, len(s))
}

func lintISO3166999(d *GS1Dictionary, s string) *lintErr {
	if s == "999" {
		return nil
	}
	return lintISO3166(d, s)
}

func lintISO3166Alpha2(_ *GS1Dictionary, s string) *lintErr {
	if len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z' {
		if c := countries.ByName(s); countryAssigned(c) && c.Alpha2() == s {
			return nil
		}
	}
	return fail(ProblemCode, 0, len(s))
}

func lintISO4217(_ *GS1Dictionary, s string) *lintErr {
	if len(s) == 3 && allDigits(s) && currencyRow(s) != "" {
		return nil
	}
	return fail(ProblemCode, 0, len(s))
}

// ISO/IEC 5218: 0 not known, 1 male, 2 female, 9 not applicable.
func lintISO5218(_ *GS1Dictionary, s string) *lintErr {
	if len(s) != 1 || !strings.Contains("0129", s) {
		return fail(ProblemCode, 0, len(s))
	}
	return nil
}

func coordinate(s string, limit uint64) *lintErr {
	if len(s) != 10 {
		return fail(ProblemLength, 0, len(s))
	}
	var v uint64
	for i := 0; i < 10; i++ {
		if !isDigit(s[i]) {
			return fail(ProblemCharset, i, 1)
		}
		v = v*10 + uint64(s[i]-'0')
	}
	if v > limit {
		return fail(ProblemRange, 0, 10)
	}
	return nil
}

func lintLatitude(_ *GS1Dictionary, s string) *lintErr  { return coordinate(s, 1800000000) }
func lintLongitude(_ *GS1Dictionary, s string) *lintErr { return coordinate(s, 3600000000) }

func lintMediaType(d *GS1Dictionary, s string) *lintErr {
	if !d.mediaTypes[s] {
		return fail(ProblemCode, 0, len(s))
	}
	return nil
}

func lintPackageType(d *GS1Dictionary, s string) *lintErr {
	if !d.packageTypes[s] {
		return fail(ProblemCode, 0, len(s))
	}
	return nil
}

func lintNonZero(_ *GS1Dictionary, s string) *lintErr {
	if e := lintNumeric(s); e != nil {
		return e
	}
	if strings.Trim(s, "0") == "" {
		return fail(ProblemRange, 0, len(s))
	}
	return nil
}

func lintNoZeroPrefix(_ *GS1Dictionary, s string) *lintErr {
	if s != "" && s[0] == '0' {
		return fail(ProblemRange, 0, 1)
	}
	return lintNumeric(s)
}

func lintZero(_ *GS1Dictionary, s string) *lintErr {
	if s == "" || strings.Trim(s, "0") != "" {
		return fail(ProblemRange, 0, len(s))
	}
	return nil
}

func lintPcenc(_ *GS1Dictionary, s string) *lintErr {
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		if i+2 >= len(s) {
			return fail(ProblemFormat, i, len(s)-i)
		}
		if !isHex(s[i+1]) || !isHex(s[i+2]) {
			return fail(ProblemFormat, i, 3)
		}
		i += 2
	}
	return nil
}

func isHex(c byte) bool { return isDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'f') }

func lintPieceOfTotal(_ *GS1Dictionary, s string) *lintErr {
	if e := lintNumeric(s); e != nil {
		return e
	}
	if s == "" || len(s)%2 != 0 {
		return fail(ProblemLength, 0, len(s))
	}
	h := len(s) / 2
	piece, total := s[:h], s[h:]
	if strings.Trim(piece, "0") == "" {
		return fail(ProblemRange, 0, h)
	}
	if strings.Trim(total, "0") == "" {
		return fail(ProblemRange, h, h)
	}
	if piece > total {
		return fail(ProblemRange, 0, len(s))
	}
	return nil
}

func lintPosInSeqSlash(_ *GS1Dictionary, s string) *lintErr {
	slash := 0
	for slash < len(s) && isDigit(s[slash]) {
		slash++
	}
	if slash == 0 || slash >= len(s) || s[slash] != '/' {
		return fail(ProblemFormat, 0, len(s))
	}
	for i := slash + 1; i < len(s); i++ {
		if !isDigit(s[i]) {
			return fail(ProblemFormat, i, 1)
		}
	}
	if slash >= len(s)-1 {
		return fail(ProblemFormat, 0, len(s))
	}
	pos, end := s[:slash], s[slash+1:]
	if pos[0] == '0' {
		return fail(ProblemRange, 0, len(pos))
	}
	if end[0] == '0' {
		return fail(ProblemRange, slash+1, len(end))
	}
	if len(pos) > len(end) || (len(pos) == len(end) && pos > end) {
		return fail(ProblemRange, 0, len(s))
	}
	return nil
}

func lintWinding(_ *GS1Dictionary, s string) *lintErr {
	if len(s) != 1 || !strings.Contains("019", s) {
		return fail(ProblemCode, 0, len(s))
	}
	return nil
}

func lintYesNo(_ *GS1Dictionary, s string) *lintErr {
	if len(s) != 1 || !strings.Contains("01", s) {
		return fail(ProblemCode, 0, len(s))
	}
	return nil
}

func lintYYYYMMD0(_ *GS1Dictionary, s string) *lintErr {
	if len(s) != 8 {
		return fail(ProblemLength, 0, len(s))
	}
	if e := lintNumeric(s); e != nil {
		return e
	}
	y := atoi(s[:4])
	m := atoi(s[4:6])
	if m < 1 || m > 12 {
		return fail(ProblemDate, 4, 2)
	}
	if atoi(s[6:]) > daysIn(y, m) {
		return fail(ProblemDate, 6, 2)
	}
	return nil
}

func lintYYYYMMDD(d *GS1Dictionary, s string) *lintErr {
	if e := lintYYYYMMD0(d, s); e != nil {
		return e
	}
	if s[6:] == "00" {
		return fail(ProblemDate, 6, 2)
	}
	return nil
}

// The GS1 Barcode Syntax Engine 1.4.1 (lint_yymmd0.c) checks a six-digit date in the century that its fixed year
// 2021 gives by GS1 General Specifications 7.12; only 00, 1900 or 2000, depends on it, and it is 2000 either way
// until 2050.
func lintYYMMD0(d *GS1Dictionary, s string) *lintErr {
	if len(s) != 6 {
		return fail(ProblemLength, 0, len(s))
	}
	if e := lintNumeric(s); e != nil {
		return e
	}
	century := "20"
	if atoi(s[:2])-21 >= 51 {
		century = "19"
	}
	if e := lintYYYYMMD0(d, century+s); e != nil {
		e.pos -= 2
		return e
	}
	return nil
}

func lintYYMMDD(d *GS1Dictionary, s string) *lintErr {
	if e := lintYYMMD0(d, s); e != nil {
		return e
	}
	if s[4:] == "00" {
		return fail(ProblemDate, 4, 2)
	}
	return nil
}

func atoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

func daysIn(y, m int) int {
	switch m {
	case 2:
		if (y%4 == 0 && y%100 != 0) || y%400 == 0 {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
