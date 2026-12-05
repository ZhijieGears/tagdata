package ops

import (
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

// The AI that carries each GS1 identification key (GS1 General Specifications, section 3 and figure 1.4.4-1).
func gs1KeyAI(key gen.CheckGs1KeyRequestKey) string {
	switch key {
	case gen.CheckGs1KeyRequestKeyGtin:
		return "01"
	case gen.CheckGs1KeyRequestKeySscc:
		return "00"
	case gen.CheckGs1KeyRequestKeyGln:
		return "414"
	case gen.CheckGs1KeyRequestKeyGrai:
		return "8003"
	case gen.CheckGs1KeyRequestKeyGiai:
		return "8004"
	case gen.CheckGs1KeyRequestKeyGsrn:
		return "8018"
	case gen.CheckGs1KeyRequestKeyGdti:
		return "253"
	case gen.CheckGs1KeyRequestKeyGinc:
		return "401"
	case gen.CheckGs1KeyRequestKeyGsin:
		return "402"
	case gen.CheckGs1KeyRequestKeyGcn:
		return "255"
	case gen.CheckGs1KeyRequestKeyCpid:
		return "8010"
	case gen.CheckGs1KeyRequestKeyGmn:
		return "8013"
	}
	return ""
}

// CheckGS1Key checks one GS1 key by the components of its AI. A GTIN of 8, 12 or 13 digits is padded with leading
// zeros to the 14 digits of AI (01) (GS1 General Specifications 3.3.2).
func CheckGS1Key(d *GS1Dictionary, key gen.CheckGs1KeyRequestKey, value string) gen.Gs1KeyResult {
	e := d.ais[gs1KeyAI(key)]
	r := gen.Gs1KeyResult{Value: value, Problems: []gen.ValueProblem{}, Ai: gen.NewOptString(e.ai)}
	v := strings.TrimSpace(value)
	if key == gen.CheckGs1KeyRequestKeyGtin && (len(v) == 8 || len(v) == 12 || len(v) == 13) {
		v = strings.Repeat("0", 14-len(v)) + v
	}
	f := (*gs1Failure)(nil)
	if v == "" {
		f = failAI(ProblemEmpty, e.ai)
	} else if f = lengthCheck(e, v); f == nil {
		_, f = d.lintValue(e, v)
	}
	if f != nil {
		r.Problems = []gen.ValueProblem{f.problem}
		if f.linter != "" {
			r.Linter = gen.NewOptString(f.linter)
			r.Markup = gen.NewOptString(f.markup)
		}
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	return r
}
