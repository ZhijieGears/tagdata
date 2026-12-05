package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

// IFA Coding System for medical devices v2.5 (IFA GmbH, 2026-04-01) appendix A and the PPN-Code Specification for
// Retail Packaging v3.06 section 5 and appendix A: an ISO/IEC 15434 message in format 06 with data identifiers 9N
// (PPN, 11 to 28 characters, the last two the mod 97 check digits), 1T (lot, 1 to 20), D (expiry YYMMDD, day 00
// for the month only, years 2000 to 2099), 16D (manufacturing date YYYYMMDD) and S (serial, 1 to 20); lots and
// serials use GS1 character set 82. Other data identifiers may follow and are skipped. The HRI "Data Identifier
// format" writes "(9N)111234567842(1T)A1234".
const (
	iso15434Header = "[)>\x1e"
	rs             = "\x1e"
	ppnSet         = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ.-"
	ppnMin         = 11
	ppnMax         = 28
	ifaMaxLot      = 20
	pznPRA         = "11"
	pznLength      = 8
)

func readISO15434(d *GS1Dictionary, s string, today time.Time) (*udi, gen.ValueProblem) {
	if !strings.HasPrefix(s, iso15434Header) || len(s) < len(iso15434Header)+3 {
		return &udi{agency: gen.UdiResultAgencyIfa}, ProblemSyntax
	}
	format, body := s[4:6], s[6:]
	body, _, _ = strings.Cut(body, rs)
	if !strings.HasPrefix(body, gs) {
		return &udi{agency: gen.UdiResultAgencyIfa}, ProblemSyntax
	}
	switch format {
	case "05":
		return readGS1UDI(d, body[1:], today)
	case "06":
		return readIFA(strings.Split(body[1:], gs))
	}
	return &udi{}, ProblemNotUDI
}

func readIFAHRI(s string) (*udi, gen.ValueProblem) {
	var fields []string
	for s != "" {
		m := s[:ifaHRIPrefix(s)]
		if m == "" {
			return &udi{agency: gen.UdiResultAgencyIfa}, ProblemSyntax
		}
		end := strings.IndexByte(s[len(m):], '(')
		if end < 0 {
			end = len(s) - len(m)
		}
		fields = append(fields, m[1:len(m)-1]+s[len(m):len(m)+end])
		s = s[len(m)+end:]
	}
	return readIFA(fields)
}

func readIFA(fields []string) (*udi, gen.ValueProblem) {
	u := &udi{agency: gen.UdiResultAgencyIfa}
	for _, f := range fields {
		i := 0
		for i < len(f) && i < 3 && isDigit(f[i]) {
			i++
		}
		if i >= len(f) || f[i] < 'A' || f[i] > 'Z' {
			return u, ProblemSyntax
		}
		id, v := f[:i+1], f[i+1:]
		var p gen.ValueProblem
		switch id {
		case "9N":
			p = ppn(v)
			if p == "" && u.di != "" {
				p = ProblemDuplicateIdentifier
			}
			u.di = v
		case "1T", "S":
			switch {
			case v == "" || len(v) > ifaMaxLot:
				p = ProblemLength
			case !inSet(cset82Chars, v):
				p = ProblemCharset
			case id == "1T" && !u.setLot(v), id == "S" && !u.setSerial(v):
				p = ProblemDuplicateIdentifier
			}
		case "D":
			p = ifaExpiry(u, v)
		case "16D":
			t, ok := date("20060102", v)
			switch {
			case len(v) != 8 || !digits(v):
				p = ProblemLength
			case !ok:
				p = ProblemDate
			case !u.setManufactured(t):
				p = ProblemDuplicateIdentifier
			}
		}
		if p != "" {
			return u, p
		}
	}
	if u.di == "" {
		return u, ProblemMissingDI
	}
	return u, ""
}

func ifaExpiry(u *udi, v string) gen.ValueProblem {
	if len(v) != 6 || !digits(v) {
		return ProblemLength
	}
	if v[4:] == "00" {
		if m := atoi(v[2:4]); m < 1 || m > 12 {
			return ProblemDate
		}
		if !u.setExpiry(time.Time{}, "20"+v[:2]+"-"+v[2:4]) {
			return ProblemDuplicateIdentifier
		}
		return ""
	}
	t, ok := date("060102", v)
	if !ok {
		return ProblemDate
	}
	if !u.setExpiry(t, "") {
		return ProblemDuplicateIdentifier
	}
	return ""
}

// IFA Check Digit Calculations of PZN, PPN and Basic UDI-DI (2024-01-26): the PPN's last two digits are the sum of
// each character's ASCII value times its weight, from 2 on the left, modulo 97; a PZN's eighth digit is the sum of
// its first seven digits times 1 to 7, modulo 11.
func ppn(v string) gen.ValueProblem {
	switch {
	case len(v) < ppnMin || len(v) > ppnMax:
		return ProblemLength
	case !inSet(ppnChars, v) || !digits(v[len(v)-2:]):
		return ProblemCharset
	}
	sum := 0
	for i := 0; i < len(v)-2; i++ {
		sum += int(v[i]) * (i + 2)
	}
	if sum%97 != atoi(v[len(v)-2:]) {
		return ProblemChecksum
	}
	if strings.HasPrefix(v, pznPRA) {
		pzn := v[2 : len(v)-2]
		if len(pzn) != pznLength {
			return ProblemLength
		}
		if !digits(pzn) {
			return ProblemCharset
		}
		sum = 0
		for i := 0; i < pznLength-1; i++ {
			sum += int(pzn[i]-'0') * (i + 1)
		}
		if sum%11 != int(pzn[pznLength-1]-'0') {
			return ProblemChecksum
		}
	}
	return ""
}
