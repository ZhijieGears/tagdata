package ops

import (
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

func withCheck(digits string) string { return digits + string(gs1CheckOf(digits)) }

// gs1Of is the GS1 AI data of an EPC of a GS1 key, in bracketed form with "(" in values escaped (TDS 2.3 7.3 to
// 7.18); "" for schemes of other keys.
func gs1Of(id epcID) string {
	p := id.parts
	var b strings.Builder
	ai := func(code, v string) {
		b.WriteByte('(')
		b.WriteString(code)
		b.WriteByte(')')
		b.WriteString(strings.ReplaceAll(v, "(", `\(`))
	}
	gtin := func() string { return withCheck(p[1][:1] + p[0] + p[1][1:]) }
	switch id.scheme {
	case "sgtin":
		ai("01", gtin())
		ai("21", p[2])
	case "lgtin":
		ai("01", gtin())
		ai("10", p[2])
	case "upui":
		ai("01", gtin())
		ai("235", p[2])
	case "itip":
		ai("8006", gtin()+p[2]+p[3])
		ai("21", p[4])
	case "sscc":
		ai("00", withCheck(p[1][:1]+p[0]+p[1][1:]))
	case "sgln":
		ai("414", withCheck(p[0]+p[1]))
		if p[2] != "0" {
			ai("254", p[2])
		}
	case "grai":
		ai("8003", "0"+withCheck(p[0]+p[1])+p[2])
	case "giai":
		ai("8004", p[0]+p[1])
	case "gsrn":
		ai("8018", withCheck(p[0]+p[1]))
	case "gsrnp":
		ai("8017", withCheck(p[0]+p[1]))
	case "gdti":
		ai("253", withCheck(p[0]+p[1])+p[2])
	case "cpi":
		ai("8010", p[0]+p[1])
		ai("8011", p[2])
	case "sgcn":
		ai("255", withCheck(p[0]+p[1])+p[2])
	case "ginc":
		ai("401", p[0]+p[1])
	case "gsin":
		ai("402", withCheck(p[0]+p[1]))
	case "pgln":
		ai("417", withCheck(p[0]+p[1]))
	}
	return b.String()
}

// sgtinExcluded tells the GTINs TDS 2.3 7.3.3 to 7.3.7 forbids in SGTINs: RCN-8 (GS1-8 prefixes 0 and 2), company
// internal numbering (04, 0001 to 0007), restricted circulation (02, 20 to 29), coupons (981 to 984, 99) and refund
// receipts (980).
func sgtinExcluded(gtin14 string) bool {
	if strings.HasPrefix(gtin14, "000000") {
		return gtin14[6] == '0' || gtin14[6] == '2'
	}
	g := gtin14[1:]
	switch {
	case strings.HasPrefix(g, "04"), strings.HasPrefix(g, "02"), g[0] == '2', strings.HasPrefix(g, "99"):
		return true
	case g[:4] >= "0001" && g[:4] <= "0007":
		return true
	case g[:3] >= "980" && g[:3] <= "984":
		return true
	}
	return false
}

// checkSGTIN applies TDS 2.3 7.3.2 to 7.3.7 to an SGTIN: no excluded GTIN, and the company prefix of a GTIN-8 is
// "00000" and its first three digits.
func checkSGTIN(id epcID) gen.ValueProblem {
	if id.scheme != "sgtin" {
		return ""
	}
	gtin := withCheck(id.parts[1][:1] + id.parts[0] + id.parts[1][1:])
	if sgtinExcluded(gtin) || (strings.HasPrefix(gtin, "000000") && len(id.parts[0]) != 8) {
		return ProblemCompanyPrefix
	}
	return ""
}

// gs1KeyScheme is an EPC scheme that a GS1 key becomes, and the AI that must come with it (TDS 2.3 section 7).
type gs1KeyScheme struct{ scheme, with string }

func gs1KeysOf() map[string][]gs1KeyScheme {
	return map[string][]gs1KeyScheme{
		"01":   {{"sgtin", "21"}, {"upui", "235"}, {"lgtin", "10"}},
		"00":   {{"sscc", ""}},
		"414":  {{"sgln", ""}},
		"8003": {{"grai", ""}},
		"8004": {{"giai", ""}},
		"8018": {{"gsrn", ""}},
		"8017": {{"gsrnp", ""}},
		"253":  {{"gdti", ""}},
		"8010": {{"cpi", "8011"}},
		"255":  {{"sgcn", ""}},
		"8006": {{"itip", "21"}},
		"401":  {{"ginc", ""}},
		"402":  {{"gsin", ""}},
		"417":  {{"pgln", ""}},
	}
}

func epcFromGS1(elements []gen.Gs1Element, scheme string, cp int) (epcID, gen.ValueProblem) {
	values := make(map[string]string, len(elements))
	for _, e := range elements {
		values[e.Ai] = e.Value
	}
	for _, e := range elements {
		for _, k := range epc.get().gs1Keys[e.Ai] {
			if scheme != "" && k.scheme != scheme {
				continue
			}
			if k.with != "" {
				if _, ok := values[k.with]; !ok {
					continue
				}
			}
			return splitGS1Key(k.scheme, e.Value, values, cp)
		}
	}
	if scheme != "" {
		return epcID{}, ProblemMissingAI
	}
	return epcID{}, ProblemNotEPC
}

// splitGS1Key splits the key of scheme into the components of its EPC (TDS 2.3 7.3 to 7.18).
func splitGS1Key(scheme, v string, values map[string]string, cp int) (epcID, gen.ValueProblem) {
	id := epcID{scheme: scheme}
	if scheme == "sgtin" || scheme == "lgtin" || scheme == "upui" || scheme == "itip" {
		if strings.HasPrefix(v, "000000") {
			cp = 8
		}
	}
	if cp == 0 {
		return id, ProblemCompanyPrefix
	}
	keyed := func(n int) ([]string, bool) {
		if len(v) < n || cp+1 > n {
			return nil, false
		}
		return []string{v[1 : 1+cp], v[:1] + v[1+cp:n]}, true
	}
	plain := func(n int) ([]string, bool) {
		if len(v) < n || cp > n {
			return nil, false
		}
		return []string{v[:cp], v[cp:n]}, true
	}
	var parts []string
	var ok bool
	switch scheme {
	case "sgtin":
		parts, ok = keyed(13)
		parts = append(parts, values["21"])
	case "lgtin":
		parts, ok = keyed(13)
		parts = append(parts, values["10"])
	case "upui":
		parts, ok = keyed(13)
		parts = append(parts, values["235"])
	case "itip":
		parts, ok = keyed(13)
		if ok {
			parts = append(parts, v[14:16], v[16:18], values["21"])
		}
	case "sscc":
		parts, ok = keyed(17)
	case "sgln":
		parts, ok = plain(12)
		ext, has := values["254"]
		if !has {
			ext = "0"
		}
		parts = append(parts, ext)
	case "grai":
		v = v[1:]
		parts, ok = plain(12)
		parts = append(parts, v[min(13, len(v)):])
	case "gdti", "sgcn":
		parts, ok = plain(12)
		parts = append(parts, v[min(13, len(v)):])
	case "giai", "ginc":
		parts, ok = plain(len(v))
	case "gsrn", "gsrnp":
		parts, ok = plain(17)
	case "cpi":
		parts, ok = plain(len(v))
		parts = append(parts, values["8011"])
	case "gsin":
		parts, ok = plain(16)
	case "pgln":
		parts, ok = plain(12)
	}
	if !ok || !inSet(digitChars, parts[0]) {
		return id, ProblemCompanyPrefix
	}
	id.parts = parts
	for i, p := range epc.get().syntaxes[scheme].parts {
		if (p == partGS3A3 || p == partPadded || p == partCPRef) && parts[i] == "" && i > 0 {
			return id, missingSerial(scheme)
		}
	}
	if p := checkEPC(id); p != "" {
		return id, p
	}
	return id, checkSGTIN(id)
}

// missingSerial: a GRAI, GDTI or SGCN without its serial component has no EPC (TDS 2.3 6.3.4, 6.3.8, 6.3.10); the
// other empty components mean the key is too short for the company prefix length.
func missingSerial(scheme string) gen.ValueProblem {
	switch scheme {
	case "grai", "gdti", "sgcn":
		return ProblemSerialRequired
	}
	return ProblemCompanyPrefix
}
