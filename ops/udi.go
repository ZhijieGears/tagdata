package ops

import (
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

type udi struct {
	agency                                   gen.UdiResultAgency
	di, lot, serial, month, donation         string
	expiry, manufactured                     time.Time
	hasExpiry, hasManufactured, hasLot, hasS bool
}

func (u *udi) setLot(v string) bool {
	if u.hasLot {
		return false
	}
	u.lot, u.hasLot = v, true
	return true
}

func (u *udi) setSerial(v string) bool {
	if u.hasS {
		return false
	}
	u.serial, u.hasS = v, true
	return true
}

func (u *udi) setExpiry(t time.Time, month string) bool {
	if u.hasExpiry {
		return false
	}
	u.expiry, u.month, u.hasExpiry = t, month, true
	return true
}

func (u *udi) setManufactured(t time.Time) bool {
	if u.hasManufactured {
		return false
	}
	u.manufactured, u.hasManufactured = t, true
	return true
}

func ParseUDI(d *GS1Dictionary, value string, today time.Time) gen.UdiResult {
	r := gen.UdiResult{Value: value, Problems: []gen.ValueProblem{}}
	u, p := readUDI(d, value, today)
	if u.agency != "" {
		r.Agency = gen.NewOptUdiResultAgency(u.agency)
	}
	if p != "" {
		r.Problems = []gen.ValueProblem{p}
		return r
	}
	r.Valid = true
	r.Di = gen.NewOptString(u.di)
	opt := func(set bool, v string) gen.OptString {
		if set {
			return gen.NewOptString(v)
		}
		return gen.OptString{}
	}
	r.Lot = opt(u.hasLot, u.lot)
	r.Serial = opt(u.hasS, u.serial)
	r.Donation = opt(u.donation != "", u.donation)
	switch {
	case u.month != "":
		r.ExpiryMonth = gen.NewOptString(u.month)
	case u.hasExpiry:
		r.Expiry = gen.NewOptDate(u.expiry)
	}
	if u.hasManufactured {
		r.Manufactured = gen.NewOptDate(u.manufactured)
	}
	return r
}

func readUDI(d *GS1Dictionary, v string, today time.Time) (*udi, gen.ValueProblem) {
	if v == "" {
		return &udi{}, ProblemEmpty
	}
	if len(v) > 3 && v[0] == ']' && strings.ContainsAny(v[3:4], "+=&[(") {
		v = v[3:]
	}
	switch {
	case v[0] == '+':
		return readHIBC(v)
	case v[0] == '=' || v[0] == '&':
		return readISBT128(v)
	case strings.HasPrefix(v, "[)>"):
		return readISO15434(d, v, today)
	case ifaHRIPrefix(v) > 0:
		return readIFAHRI(v)
	case v[0] == '(' || v[0] == ']' || isDigit(v[0]) || strings.HasPrefix(strings.ToLower(v), "http"):
		return readGS1UDI(d, v, today)
	}
	return &udi{}, ProblemNotUDI
}

// FDA UDI data delimiters for GS1 (https://accessgudid.nlm.nih.gov/resources/home, "Issuing Agency Data
// Delimiters"): (01) DI, (10) lot, (21) serial, (17) expiry, (11) manufacturing date.
func readGS1UDI(d *GS1Dictionary, v string, today time.Time) (*udi, gen.ValueProblem) {
	u := &udi{agency: gen.UdiResultAgencyGs1}
	r := ParseGS1(d, v, CanonicalStem, today)
	if !r.Valid {
		return u, r.Problems[0]
	}
	for _, e := range r.Elements {
		switch e.Ai {
		case "01":
			u.di = e.Value
		case "10":
			u.setLot(e.Value)
		case "21":
			u.setSerial(e.Value)
		case "17":
			u.setExpiry(e.Date.Value, e.Month.Value)
		case "11":
			u.setManufactured(e.Date.Value)
		}
	}
	if u.di == "" {
		return u, ProblemMissingDI
	}
	return u, ""
}

func date(layout, s string) (time.Time, bool) {
	t, err := time.Parse(layout, s)
	return t, err == nil
}

func julian(year int, jjj string) (time.Time, bool) {
	n, err := strconv.Atoi(jjj)
	if err != nil || len(jjj) != 3 {
		return time.Time{}, false
	}
	t := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n-1)
	return t, n >= 1 && t.Year() == year
}

func digits(s string) bool { return s != "" && allDigits(s) }

var (
	hibcMod43Chars = charset{0x3ffe83100000000, 0x7fffffe}
	hibcAlnumChars = charset{0x3ff000000000000, 0x7fffffe}
	hibcLotChars   = charset{0x3ff600000000000, 0x7fffffe}
	ppnChars       = charset{0x3ff600000000000, 0x7fffffe}
	isbtFINChars   = charset{0x3ff000000000000, 0x7ff7ffe}
	isbtAlnumChars = charset{0x3ff000000000000, 0x7fffffe}
	isbtFlagsChars = charset{0x3ff000000000000, 0x3fd7dfe}
)

func inSet(set charset, s string) bool {
	for i := 0; i < len(s); i++ {
		if !set.has(s[i]) {
			return false
		}
	}
	return true
}

// ifaHRIPrefix is the length of a leading "(DI)", a data identifier of up to three digits and a letter (ANSI
// MH10.8.2 as the IFA Coding System for medical devices v2.5 4.3.2 writes it), or 0.
func ifaHRIPrefix(s string) int {
	i := 1
	if s == "" || s[0] != '(' {
		return 0
	}
	for i < len(s) && i <= 3 && isDigit(s[i]) {
		i++
	}
	if i+1 < len(s) && s[i] >= 'A' && s[i] <= 'Z' && s[i+1] == ')' {
		return i + 2
	}
	return 0
}
