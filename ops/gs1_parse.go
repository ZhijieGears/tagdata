package ops

import (
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

const gs = "\x1d"

type gs1Value struct {
	entry     *gs1AI
	value     string
	pathOrder int
}

const attribute = -1

type gs1Failure struct {
	problem gen.ValueProblem
	ai      string
	linter  string
	markup  string
}

func failAI(p gen.ValueProblem, ai string) *gs1Failure { return &gs1Failure{problem: p, ai: ai} }

type gs1Message struct {
	values []gs1Value
	form   gen.Gs1ResultForm
	symID  string
}

// lengthCheck is what the GS1 Barcode Syntax Engine 1.4.1 checks when it reads bracketed AIs and Digital Link URIs,
// before any linter runs (ai.c gs1_aiValLengthContentCheck).
func lengthCheck(e *gs1AI, v string) *gs1Failure {
	if len(v) < e.min || len(v) > e.max {
		return failAI(ProblemLength, e.ai)
	}
	return nil
}

// lintValue applies the components of an AI to the start of data, the way GS1 Barcode Syntax Engine 1.4.1 ai.c validate_ai_val does: each
// component takes as much as it may, then its character set and its linters run. It returns how much it took.
func (d *GS1Dictionary) lintValue(e *gs1AI, data string) (int, *gs1Failure) {
	if data == "" {
		return 0, failAI(ProblemLength, e.ai)
	}
	p := 0
	for _, part := range e.parts {
		n := min(len(data)-p, part.max)
		if part.optional && n == 0 {
			continue
		}
		if n < part.min {
			return 0, failAI(ProblemLength, e.ai)
		}
		comp := data[p : p+n]
		for i, check := range part.checks {
			err := check(d, comp)
			if err == nil {
				continue
			}
			at := p + err.pos
			markup := "(" + e.ai + ")" + data[:at] + "|" + data[at:at+err.n] + "|" + data[at+err.n:p+n]
			return 0, &gs1Failure{problem: err.problem, ai: e.ai, linter: part.names[i], markup: markup}
		}
		p += n
	}
	return p, nil
}

func csetName(cset byte) string {
	switch cset {
	case 'N':
		return "csetnumeric"
	case 'Y':
		return "cset39"
	case 'Z':
		return "cset64"
	}
	return "cset82"
}

// parseRaw reads AI data written without brackets, with GS standing for FNC1 (GS1 Barcode Syntax Engine 1.4.1 ai.c gs1_processAIdata).
func (d *GS1Dictionary) parseRaw(data string) ([]gs1Value, *gs1Failure) {
	if data == "" {
		return nil, failAI(ProblemEmpty, "")
	}
	var out []gs1Value
	for data != "" {
		e := d.lookupRaw(data)
		if e == nil {
			return nil, failAI(ProblemUnknownAI, "")
		}
		rest := data[len(e.ai):]
		r := strings.Index(rest, gs)
		if r < 0 {
			r = len(rest)
		}
		if e.fixed && e.max < r {
			r = e.max
		}
		n, f := d.lintValue(e, rest[:r])
		if f != nil {
			return nil, f
		}
		out = append(out, gs1Value{entry: e, value: rest[:n], pathOrder: attribute})
		rest = rest[n:]
		if !e.fixed && rest != "" && !strings.HasPrefix(rest, gs) {
			return nil, failAI(ProblemLength, e.ai)
		}
		data = strings.TrimPrefix(rest, gs)
	}
	return out, nil
}

// parseBracketed reads "(01)09520123456788(10)ABC"; "\(" is a "(" inside a value (GS1 Barcode Syntax Engine 1.4.1 ai.c gs1_parseAIdata).
func (d *GS1Dictionary) parseBracketed(data string) ([]gs1Value, *gs1Failure) {
	var out []gs1Value
	for data != "" {
		if data[0] != '(' {
			return nil, failAI(ProblemSyntax, "")
		}
		end := strings.IndexByte(data, ')')
		if end < 0 {
			return nil, failAI(ProblemSyntax, "")
		}
		ai := data[1:end]
		e := d.ais[ai]
		if e == nil {
			return nil, failAI(ProblemUnknownAI, ai)
		}
		data = data[end+1:]
		if data == "" {
			return nil, failAI(ProblemSyntax, ai)
		}
		var v string
		v, data = bracketedValue(data)
		if f := lengthCheck(e, v); f != nil {
			return nil, f
		}
		out = append(out, gs1Value{entry: e, value: v, pathOrder: attribute})
	}
	return out, d.lintAll(out)
}

func bracketedValue(data string) (value, rest string) {
	i := strings.IndexByte(data, '(')
	if i < 0 {
		return data, ""
	}
	if i == 0 || data[i-1] != '\\' {
		return data[:i], data[i:]
	}
	var v strings.Builder
	for {
		if i < 0 {
			v.WriteString(data)
			return v.String(), ""
		}
		if i > 0 && data[i-1] == '\\' {
			v.WriteString(data[:i-1])
			v.WriteByte('(')
			data = data[i+1:]
			i = strings.IndexByte(data, '(')
			continue
		}
		v.WriteString(data[:i])
		return v.String(), data[i:]
	}
}

func (d *GS1Dictionary) lintAll(values []gs1Value) *gs1Failure {
	for _, v := range values {
		if n, f := d.lintValue(v.entry, v.value); f != nil {
			return f
		} else if n != len(v.value) {
			return failAI(ProblemLength, v.entry.ai)
		}
	}
	return nil
}

// parseScanData reads what a scanner sends: an AIM symbology identifier, then the message (GS1 General
// Specifications 5.4.2; scandata.c gs1_processScanData).
func (d *GS1Dictionary) parseScanData(data string) (gs1Message, *gs1Failure) {
	m := gs1Message{form: gen.Gs1ResultFormScanData}
	if len(data) < 3 {
		return m, failAI(ProblemSyntax, "")
	}
	m.symID, data = data[:3], data[3:]
	var err *gs1Failure
	switch m.symID {
	case "]C1", "]e0", "]d2", "]Q3", "]J1":
		m.values, err = d.parseRaw(data)
	case "]E0", "]E4":
		primary := 13
		if m.symID == "]E4" {
			primary = 8
		}
		if len(data) < primary {
			return m, failAI(ProblemLength, "01")
		}
		cc, composite := strings.CutPrefix(data[primary:], "|]e0")
		if !composite && len(data) > primary {
			return m, failAI(ProblemLength, "01")
		}
		gtin := strings.Repeat("0", 14-primary) + data[:primary]
		if !allDigits(gtin) {
			return m, failAI(ProblemCharset, "01")
		}
		if gs1CheckDigit(gtin) != gtin[13] {
			return m, failAI(ProblemChecksum, "01")
		}
		m.values = []gs1Value{{entry: d.ais["01"], value: gtin, pathOrder: attribute}}
		if composite {
			more, f := d.parseRaw(cc)
			if f != nil {
				return m, f
			}
			m.values = append(m.values, more...)
		}
	case "]d1", "]Q1", "]J0":
		if !isDLURI(data) {
			return m, failAI(ProblemNotGS1, "")
		}
		m.values, err = d.parseDL(data)
	default:
		return m, failAI(ProblemUnsupportedSymbology, "")
	}
	return m, err
}

func isDLURI(s string) bool {
	for _, p := range []string{"https://", "HTTPS://", "http://", "HTTP://"} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func (d *GS1Dictionary) read(value string) (gs1Message, *gs1Failure) {
	var m gs1Message
	var f *gs1Failure
	switch {
	case value == "":
		return m, failAI(ProblemEmpty, "")
	case value[0] == ']':
		return d.parseScanData(value)
	case value[0] == '(':
		m.form = gen.Gs1ResultFormBracketed
		m.values, f = d.parseBracketed(value)
	case isDLURI(value):
		m.form = gen.Gs1ResultFormDigitalLink
		m.values, f = d.parseDL(value)
	case isDigit(value[0]):
		m.form = gen.Gs1ResultFormElementString
		m.values, f = d.parseRaw(value)
	default:
		return m, failAI(ProblemNotGS1, "")
	}
	return m, f
}

func patternExists(values []gs1Value, pattern, ignore string) *gs1Value {
	for i := range values {
		if values[i].entry.ai != ignore && matchesPattern(pattern, values[i].entry.ai) {
			return &values[i]
		}
	}
	return nil
}

// validate checks the AIs together, as GS1 Barcode Syntax Engine 1.4.1 ai.c gs1_validateAIs does: mutually exclusive AIs, required associations,
// repeated AIs with different values, and the serial component a digital signature (8030) needs.
func (d *GS1Dictionary) validate(values []gs1Value) *gs1Failure {
	sorted := slices.Clone(values)
	slices.SortStableFunc(sorted, func(a, b gs1Value) int { return strings.Compare(a.entry.ai, b.entry.ai) })
	for _, v := range sorted {
		for _, ex := range v.entry.ex {
			for _, p := range ex {
				if patternExists(sorted, p, v.entry.ai) != nil {
					return failAI(ProblemExclusiveAI, v.entry.ai)
				}
			}
		}
	}
	for _, v := range sorted {
		for _, req := range v.entry.req {
			satisfied := false
			for _, group := range req {
				all := true
				for _, p := range group {
					if patternExists(sorted, p, v.entry.ai) == nil {
						all = false
					}
				}
				if all {
					satisfied = true
					break
				}
			}
			if !satisfied {
				return failAI(ProblemMissingAI, v.entry.ai)
			}
		}
	}
	for i := 1; i < len(sorted); i++ {
		if sorted[i].entry.ai == sorted[i-1].entry.ai && sorted[i].value != sorted[i-1].value {
			return failAI(ProblemConflictingAI, sorted[i].entry.ai)
		}
	}
	if patternExists(sorted, "8030", "") != nil {
		for _, ai := range []string{"253", "255", "8003"} {
			if v := patternExists(sorted, ai, ""); v != nil && len(v.value) == v.entry.min {
				return failAI(ProblemSerialRequired, ai)
			}
		}
	}
	return nil
}

// ParseGS1 reads GS1 AI data in any of its written forms and gives it in every form.
func ParseGS1(d *GS1Dictionary, value, stem string, today time.Time) gen.Gs1Result {
	r := gen.Gs1Result{Value: value, Problems: []gen.ValueProblem{}, Elements: []gen.Gs1Element{}}
	m, f := d.read(value)
	if f == nil {
		f = d.validate(m.values)
	}
	if m.form != "" {
		r.Form = gen.NewOptGs1ResultForm(m.form)
	}
	if m.symID != "" {
		r.SymbologyIdentifier = gen.NewOptString(m.symID)
	}
	if f != nil {
		r.Problems = []gen.ValueProblem{f.problem}
		if f.ai != "" {
			r.Ai = gen.NewOptString(f.ai)
		}
		if f.linter != "" {
			r.Linter = gen.NewOptString(f.linter)
			r.Markup = gen.NewOptString(f.markup)
		}
		return r
	}
	r.Valid = true
	size := 0
	for _, v := range m.values {
		size += len(v.entry.ai) + len(v.value) + 2
	}
	var bracketed, element strings.Builder
	bracketed.Grow(size)
	element.Grow(size)
	r.Elements = make([]gen.Gs1Element, 0, len(m.values))
	for i, v := range m.values {
		el := gen.Gs1Element{Ai: v.entry.ai, Title: v.entry.title, Value: v.value}
		dateOf(v, today, &el)
		r.Elements = append(r.Elements, el)
		bracketed.WriteString("(" + v.entry.ai + ")" + strings.ReplaceAll(v.value, "(", `\(`))
		element.WriteString(v.entry.ai + v.value)
		if !v.entry.fixed && i < len(m.values)-1 {
			element.WriteString(gs)
		}
	}
	r.Bracketed = gen.NewOptString(bracketed.String())
	r.ElementString = gen.NewOptString(element.String())
	if uri, ok := d.digitalLink(m.values, stem); ok {
		r.DigitalLink = gen.NewOptString(uri)
	}
	return r
}

// dateOf gives the date that the first component of a date AI encodes; a six-digit year takes its century by GS1
// General Specifications 7.12, and day 00 (the day not given) leaves only the month.
func dateOf(v gs1Value, today time.Time, el *gen.Gs1Element) {
	if len(v.entry.parts[0].linters) == 0 {
		return
	}
	var ymd string
	switch v.entry.parts[0].linters[0] {
	case "yymmd0", "yymmdd":
		yy := atoi(v.value[:2])
		cur := today.Year()
		base := cur - cur%100
		switch diff := yy - cur%100; {
		case diff >= 51:
			base -= 100
		case diff <= -50:
			base += 100
		}
		ymd = itoa4(base+yy) + v.value[2:6]
	case "yyyymmd0", "yyyymmdd":
		ymd = v.value[:8]
	default:
		return
	}
	if ymd[6:] == "00" {
		el.Month = gen.NewOptString(ymd[:4] + "-" + ymd[4:6])
		return
	}
	t, err := time.Parse("20060102", ymd)
	if err == nil {
		el.Date = gen.NewOptDate(t)
	}
}

func itoa4(n int) string {
	return string([]byte{byte('0' + n/1000%10), byte('0' + n/100%10), byte('0' + n/10%10), byte('0' + n%10)})
}
