package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

// HIBC Supplier Labeling Standard ANSI/HIBC 2.6-2016 (R2026): table B1 gives the Mod 43 values; product numbers are
// A-Z and 0-9 (2.1.1); lot and serial numbers may also hold "." and "-" (3.0).
const (
	hibcMod43        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%"
	hibcAlnum        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	hibcLotSet       = hibcAlnum + ".-"
	hibcMaxPCN       = 18
	hibcMaxLot       = 18
	hibcLICSize      = 4
	hibcMaxLegacyLot = 13
)

func readHIBC(s string) (*udi, gen.ValueProblem) {
	u := &udi{agency: gen.UdiResultAgencyHibcc}
	if len(s) < 3 {
		return u, ProblemLength
	}
	if !inSet(hibcMod43Chars, s) {
		return u, ProblemCharset
	}
	body := s[:len(s)-1]
	sum := 0
	for i := 0; i < len(body); i++ {
		sum += strings.IndexByte(hibcMod43, body[i])
	}
	if hibcMod43[sum%43] != s[len(s)-1] {
		return u, ProblemChecksum
	}
	data := body[1:]
	if data[0] < 'A' || data[0] > 'Z' {
		return u, ProblemMissingDI
	}
	primary, rest, concatenated := strings.Cut(data, "/")
	if len(primary) < hibcLICSize+2 || len(primary) > hibcLICSize+hibcMaxPCN+1 {
		return u, ProblemLength
	}
	if !inSet(hibcAlnumChars, primary[:len(primary)-1]) || !isDigit(primary[len(primary)-1]) {
		return u, ProblemCharset
	}
	u.di = primary
	if !concatenated {
		return u, ""
	}
	fields := strings.Split(rest, "/")
	if p := hibcSecondary(u, fields[0]); p != "" {
		return u, p
	}
	for _, f := range fields[1:] {
		if p := hibcSupplemental(u, f); p != "" {
			return u, p
		}
	}
	return u, ""
}

// The secondary data structure (ANSI/HIBC 2.6 table 2, appendices E and F), after the "+" that concatenation drops;
// a Julian date may be followed by a lot of up to 13 characters (table 2 note 2).
func hibcSecondary(u *udi, s string) gen.ValueProblem {
	var lot bool
	var rest string
	switch {
	case s == "":
		return ProblemFormat
	case isDigit(s[0]):
		if len(s) < 5 || !digits(s[:5]) {
			return ProblemDate
		}
		t, ok := julian(2000+atoi(s[:2]), s[2:5])
		if !ok {
			return ProblemDate
		}
		u.setExpiry(t, "")
		switch {
		case s[5:] == "":
			return ""
		case len(s[5:]) > hibcMaxLegacyLot:
			return ProblemLength
		}
		return hibcLotOrSerial(u, s[5:], true)
	case strings.HasPrefix(s, "$$+"):
		rest = s[3:]
	case strings.HasPrefix(s, "$$"):
		lot, rest = true, s[2:]
	case strings.HasPrefix(s, "$+"):
		if s[2:] == "" {
			return ProblemLength
		}
		return hibcLotOrSerial(u, s[2:], false)
	case s[0] == '$':
		if s[1:] == "" {
			return ProblemLength
		}
		return hibcLotOrSerial(u, s[1:], true)
	default:
		return ProblemFormat
	}
	rest, p := hibcDate(u, rest)
	if p != "" {
		return p
	}
	if rest == "" {
		return ""
	}
	return hibcLotOrSerial(u, rest, lot)
}

// The date format digit after "$$" or "$$+" (ANSI/HIBC 2.6 appendix E1.1); hours are not kept.
func hibcDate(u *udi, s string) (string, gen.ValueProblem) {
	if s == "" {
		return "", ProblemFormat
	}
	take := func(n int) (string, bool) {
		if len(s) < n || !digits(s[:n]) {
			return "", false
		}
		v := s[:n]
		s = s[n:]
		return v, true
	}
	hour := func() bool {
		h, ok := take(2)
		return ok && atoi(h) <= 23
	}
	switch s[0] {
	case '0', '1':
		v, ok := take(4)
		if !ok || atoi(v[:2]) < 1 || atoi(v[:2]) > 12 {
			return "", ProblemDate
		}
		t, _ := date("0601", v[2:]+v[:2])
		u.setExpiry(t, "20"+v[2:]+"-"+v[:2])
		return s, ""
	case '7':
		return s[1:], ""
	case '2', '3', '4', '5', '6':
	default:
		return "", ProblemFormat
	}
	f := s[0]
	s = s[1:]
	var t time.Time
	var ok bool
	switch f {
	case '2':
		var v string
		if v, ok = take(6); ok {
			t, ok = date("060102", v[4:]+v[:4])
		}
	case '3', '4':
		var v string
		if v, ok = take(6); ok {
			t, ok = date("060102", v)
		}
		if ok && f == '4' && !hour() {
			return "", ProblemTime
		}
	case '5', '6':
		var v string
		if v, ok = take(5); ok {
			t, ok = julian(2000+atoi(v[:2]), v[2:])
		}
		if ok && f == '6' && !hour() {
			return "", ProblemTime
		}
	}
	if !ok {
		return "", ProblemDate
	}
	u.setExpiry(t, "")
	return s, ""
}

func hibcLotOrSerial(u *udi, s string, lot bool) gen.ValueProblem {
	if len(s) > hibcMaxLot {
		return ProblemLength
	}
	if !inSet(hibcLotChars, s) {
		return ProblemCharset
	}
	if lot {
		u.setLot(s)
	} else {
		u.setSerial(s)
	}
	return ""
}

// Secondary supplemental data (ANSI/HIBC 2.6 section 2.3): S serial, 16D date of manufacture, 14D expiry date
// (both YYYYMMDD), Q quantity (1 to 5 digits).
func hibcSupplemental(u *udi, f string) gen.ValueProblem {
	switch {
	case strings.HasPrefix(f, "16D"), strings.HasPrefix(f, "14D"):
		v := f[3:]
		if len(v) != 8 || !digits(v) {
			return ProblemLength
		}
		t, ok := date("20060102", v)
		if !ok {
			return ProblemDate
		}
		if f[1] == '6' && !u.setManufactured(t) || f[1] == '4' && !u.setExpiry(t, "") {
			return ProblemDuplicateIdentifier
		}
	case strings.HasPrefix(f, "S"):
		if f[1:] == "" || len(f[1:]) > hibcMaxLot {
			return ProblemLength
		}
		if !inSet(hibcLotChars, f[1:]) {
			return ProblemCharset
		}
		if !u.setSerial(f[1:]) {
			return ProblemDuplicateIdentifier
		}
	case strings.HasPrefix(f, "Q"):
		if len(f) < 2 || len(f) > 6 || !digits(f[1:]) {
			return ProblemLength
		}
	default:
		return ProblemFormat
	}
	return ""
}
