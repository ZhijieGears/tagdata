package ops

import (
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

// The AI that carries each GS1 identification key (GS1 General Specifications, section 3 and figure 1.4.4-1).
var gs1KeyAIs = map[gen.CheckGs1KeyRequestKey]string{
	gen.CheckGs1KeyRequestKeyGtin: "01", gen.CheckGs1KeyRequestKeySscc: "00", gen.CheckGs1KeyRequestKeyGln: "414",
	gen.CheckGs1KeyRequestKeyGrai: "8003", gen.CheckGs1KeyRequestKeyGiai: "8004", gen.CheckGs1KeyRequestKeyGsrn: "8018",
	gen.CheckGs1KeyRequestKeyGdti: "253", gen.CheckGs1KeyRequestKeyGinc: "401", gen.CheckGs1KeyRequestKeyGsin: "402",
	gen.CheckGs1KeyRequestKeyGcn: "255", gen.CheckGs1KeyRequestKeyCpid: "8010", gen.CheckGs1KeyRequestKeyGmn: "8013",
}

// CheckGS1Key checks one GS1 key by the components of its AI. A GTIN of 8, 12 or 13 digits is padded with leading
// zeros to the 14 digits of AI (01) (GS1 General Specifications 3.3.2).
func CheckGS1Key(d *GS1Dictionary, key gen.CheckGs1KeyRequestKey, value string) gen.Gs1KeyResult {
	e := d.ais[gs1KeyAIs[key]]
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
