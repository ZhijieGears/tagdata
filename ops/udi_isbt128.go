package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

// ISBT 128 data structures for medical devices (ICCBBA ST-011 Coding and Labeling of Medical Devices Using ISBT 128
// v1.9.0): 034 processor product identification code =/ (the DI), 001 donation identification number = followed by
// its first character, 032 product divisions =, (the serial), 004 expiration date =>, 008 production date =},
// 035 MPHO lot number &,1 and 023 compound message =+. A compound message begins with the DI and holds the donation
// identification number and the product divisions (section 4.1).
const (
	isbtAlnum   = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	isbtFIN     = "0123456789ABCDEFGHIJKLMNPQRSTUVWXYZ"
	isbtDINLead = "123456789ABCDEFGHIJKLMNPQRSTUVWXYZ"
	isbtFlags   = "0123456789ABCDEFGHJKLMNPRSTUVWXY"
	isbtMaxLot  = 18
)

// cyyjjj: the century digit counts centuries from 2000 (ST-011 3.3 example: 025031 is 31 January 2025).
func isbtDate(s string) (time.Time, bool) {
	if !digits(s) {
		return time.Time{}, false
	}
	return julian(2000+100*atoi(s[:1])+atoi(s[1:3]), s[3:])
}

func readISBT128(s string) (*udi, gen.ValueProblem) {
	u := &udi{agency: gen.UdiResultAgencyIccbba}
	count, structures := -1, 0
	var hasDI, hasDonation bool
	for pos := 0; pos < len(s); {
		next := func(from int) int {
			if i := strings.IndexAny(s[from:], "=&"); i >= 0 {
				return from + i
			}
			return len(s)
		}
		end := 0
		fixed := func(id, n int) (string, gen.ValueProblem) {
			end = next(pos + id)
			if end-pos-id != n {
				return "", ProblemLength
			}
			return s[pos+id : end], ""
		}
		var p gen.ValueProblem
		var v string
		switch {
		case strings.HasPrefix(s[pos:], "=+"):
			if pos != 0 {
				return u, ProblemFormat
			}
			if v, p = fixed(2, 5); p == "" && !digits(v) {
				p = ProblemCharset
			}
			if p != "" {
				return u, p
			}
			count = atoi(v[:2])
			pos = end
			continue
		case strings.HasPrefix(s[pos:], "=/"):
			if v, p = fixed(2, 16); p == "" && (!inSet(isbtFINChars, v[:5]) || !inSet(isbtAlnumChars, v[5:])) {
				p = ProblemCharset
			}
			if p == "" && structures != 0 {
				p = ProblemFormat
			}
			u.di, hasDI = v, true
		case strings.HasPrefix(s[pos:], "=,"):
			if v, p = fixed(2, 6); p == "" && !inSet(isbtAlnumChars, v) {
				p = ProblemCharset
			}
			if p == "" && v == "000000" {
				p = ProblemRange
			}
			if p == "" && !u.setSerial(v) {
				p = ProblemDuplicateIdentifier
			}
		case strings.HasPrefix(s[pos:], "=>"), strings.HasPrefix(s[pos:], "=}"):
			if v, p = fixed(2, 6); p == "" {
				t, ok := isbtDate(v)
				switch {
				case !ok:
					p = ProblemDate
				case s[pos+1] == '>' && !u.setExpiry(t, ""):
					p = ProblemDuplicateIdentifier
				case s[pos+1] == '}' && !u.setManufactured(t):
					p = ProblemDuplicateIdentifier
				}
			}
		case strings.HasPrefix(s[pos:], "&,1"):
			end = next(pos + 3)
			v = s[pos+3 : end]
			switch {
			case v == "" || len(v) > isbtMaxLot:
				p = ProblemLength
			case !inSet(isbtAlnumChars, v):
				p = ProblemCharset
			case !u.setLot(v):
				p = ProblemDuplicateIdentifier
			}
		case s[pos] == '=' && pos+1 < len(s) && strings.IndexByte(isbtDINLead, s[pos+1]) >= 0:
			if v, p = fixed(1, 15); p == "" && (!inSet(isbtFINChars, v[:3]) || !digits(v[3:13]) || !inSet(isbtFlagsChars, v[13:])) {
				p = ProblemCharset
			}
			if p == "" && hasDonation {
				p = ProblemDuplicateIdentifier
			}
			u.donation, hasDonation = v[:min(13, len(v))], true
		default:
			return u, ProblemFormat
		}
		if p != "" {
			return u, p
		}
		structures++
		pos = end
	}
	switch {
	case count >= 0 && count != structures:
		return u, ProblemFormat
	case !hasDI:
		return u, ProblemMissingDI
	case !hasDonation || !u.hasS:
		return u, ProblemMissingPI
	}
	return u, ""
}
