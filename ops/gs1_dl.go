package ops

import (
	"slices"
	"strings"
)

// GS1 Digital Link URIs (GS1 Digital Link Standard: URI Syntax 1.4), read and written as the GS1 Barcode Syntax
// Engine 1.4.1 does (dl.c gs1_parseDLuri and gs1_generateDLuri), without convenience alphas and without padding
// zero-suppressed GTINs in the path.

const (
	uriCharacters  = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?#[]@!$&'()*+,;=%"
	badDomainChars = "_~?#@!$&'()*+,;=%"
	CanonicalStem  = "https://id.gs1.org"
)

func unreserved(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || isDigit(c) || c == '-' || c == '.' || c == '_' || c == '~'
}

func hexNibble(c byte) (byte, bool) {
	switch {
	case isDigit(c):
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}

// As GS1 Barcode Syntax Engine 1.4.1 dl.c URIunescape: a "%" not followed by two hex digits stays, and a decoded
// NUL fails.
func uriUnescape(in string, query bool) (string, bool) {
	if strings.IndexByte(in, '%') < 0 && (!query || strings.IndexByte(in, '+') < 0) {
		return in, true
	}
	var b strings.Builder
	for i := 0; i < len(in); i++ {
		if i < len(in)-2 && in[i] == '%' {
			hi, ok1 := hexNibble(in[i+1])
			lo, ok2 := hexNibble(in[i+2])
			if ok1 && ok2 {
				c := hi<<4 | lo
				if c == 0 {
					return "", false
				}
				b.WriteByte(c)
				i += 2
				continue
			}
		}
		if query && in[i] == '+' {
			b.WriteByte(' ')
		} else {
			b.WriteByte(in[i])
		}
	}
	return b.String(), true
}

func uriEscape(in string, query bool) string {
	const hex = "0123456789ABCDEF"
	plain := true
	for i := 0; i < len(in) && plain; i++ {
		plain = unreserved(in[i])
	}
	if plain {
		return in
	}
	var b strings.Builder
	for i := 0; i < len(in); i++ {
		c := in[i]
		switch {
		case unreserved(c):
			b.WriteByte(c)
		case c == ' ' && query:
			b.WriteByte('+')
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

func (d *GS1Dictionary) exactAI(ai string) *gs1AI {
	if len(ai) < 2 || len(ai) > 4 || !allDigits(ai) {
		return nil
	}
	return d.ais[ai]
}

func (d *GS1Dictionary) parseDL(uri string) ([]gs1Value, *gs1Failure) {
	for i := 0; i < len(uri); i++ {
		if strings.IndexByte(uriCharacters, uri[i]) < 0 {
			return nil, failAI(ProblemSyntax, "")
		}
	}
	rest := uri[strings.Index(uri, "://")+3:]
	slash := strings.IndexByte(rest, '/')
	if slash < 1 || strings.ContainsAny(rest[:slash], badDomainChars) {
		return nil, failAI(ProblemSyntax, "")
	}
	path := rest[slash:]
	path, _, _ = strings.Cut(path, "#")
	path, query, _ := strings.Cut(path, "?")

	dp := -1
	r := len(path)
	for r > 0 {
		r = strings.LastIndexByte(path[:r], '/')
		if r <= 0 {
			break
		}
		p := strings.LastIndexByte(path[:r], '/')
		e := d.exactAI(path[p+1 : r])
		if e == nil {
			break
		}
		if d.isDLKey(e.ai) {
			dp = p
			break
		}
		r = p
	}
	if dp < 0 {
		return nil, failAI(ProblemNoPrimaryKey, "")
	}
	values := make([]gs1Value, 0, strings.Count(path[dp:], "/")/2+strings.Count(query, "&")+1)
	for rest := path[dp+1:]; ; {
		ai, after, ok := strings.Cut(rest, "/")
		if !ok {
			break
		}
		segment, next, _ := strings.Cut(after, "/")
		rest = next
		e := d.exactAI(ai)
		if segment == "" {
			return nil, failAI(ProblemLength, e.ai)
		}
		v, ok := uriUnescape(segment, false)
		if !ok {
			return nil, failAI(ProblemCharset, e.ai)
		}
		if f := lengthCheck(e, v); f != nil {
			return nil, f
		}
		values = append(values, gs1Value{entry: e, value: v, pathOrder: len(values)})
	}
	numPath := len(values)
	for rest := query; rest != ""; {
		var param string
		param, rest, _ = strings.Cut(rest, "&")
		k, v, ok := strings.Cut(param, "=")
		if !ok || !allDigits(k) {
			continue
		}
		e := d.exactAI(k)
		if e == nil {
			return nil, failAI(ProblemUnknownAI, k)
		}
		if v == "" {
			return nil, failAI(ProblemLength, e.ai)
		}
		v, ok = uriUnescape(v, true)
		if !ok {
			return nil, failAI(ProblemCharset, e.ai)
		}
		if e.ai == "01" && (len(v) == 13 || len(v) == 12 || len(v) == 8) {
			v = strings.Repeat("0", 14-len(v)) + v
		}
		if f := lengthCheck(e, v); f != nil {
			return nil, f
		}
		values = append(values, gs1Value{entry: e, value: v, pathOrder: attribute})
	}
	pathSeq := make([]string, numPath)
	for i := 0; i < numPath; i++ {
		pathSeq[i] = values[i].entry.ai
	}
	if !d.dlSequences[strings.Join(pathSeq, " ")] {
		return nil, failAI(ProblemKeyQualifiers, "")
	}
	sorted := slices.Clone(values)
	slices.SortStableFunc(sorted, func(a, b gs1Value) int { return strings.Compare(a.entry.ai, b.entry.ai) })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].entry.ai == sorted[i-1].entry.ai {
			return nil, failAI(ProblemDuplicateAI, sorted[i].entry.ai)
		}
	}
	for _, v := range sorted {
		if v.pathOrder != attribute {
			continue
		}
		if !v.entry.dlAttr {
			return nil, failAI(ProblemNotAttribute, v.entry.ai)
		}
		for j := 1; j <= numPath; j++ {
			seq := slices.Concat(pathSeq[:j], []string{v.entry.ai}, pathSeq[j:])
			if d.dlSequences[strings.Join(seq, " ")] {
				return nil, failAI(ProblemBelongsInPath, v.entry.ai)
			}
		}
	}
	return values, d.lintAll(values)
}

// As GS1 Barcode Syntax Engine 1.4.1 dl.c gs1_generateDLuri: values read from a URI keep their path; otherwise the first
// primary key takes the longest sequence of key qualifiers that the data has, and the rest become query
// parameters, fixed-length AIs first.
func (d *GS1Dictionary) digitalLink(values []gs1Value, stem string) (string, bool) {
	var path []gs1Value
	for _, v := range values {
		if v.pathOrder != attribute {
			path = append(path, v)
		}
	}
	slices.SortFunc(path, func(a, b gs1Value) int { return a.pathOrder - b.pathOrder })
	if len(path) == 0 {
		key := ""
		for _, v := range values {
			if d.isDLKey(v.entry.ai) {
				key = v.entry.ai
				break
			}
		}
		if key == "" {
			return "", false
		}
		best := []string{key}
		for _, seq := range d.dlSeqsOfKey[key] {
			all := true
			for _, ai := range seq[1:] {
				if patternExists(values, ai, "") == nil {
					all = false
					break
				}
			}
			if all && len(seq) > len(best) {
				best = seq
			}
		}
		for _, ai := range best {
			path = append(path, *patternExists(values, ai, ""))
		}
	}
	var b strings.Builder
	b.Grow(len(stem) + 64)
	b.WriteString(strings.TrimSuffix(stem, "/"))
	emitted := map[string]bool{}
	for _, v := range path {
		b.WriteString("/" + v.entry.ai + "/" + uriEscape(v.value, false))
		emitted[v.entry.ai] = true
	}
	sep := "?"
	for _, fixed := range []bool{true, false} {
		for _, v := range values {
			if v.pathOrder != attribute || v.entry.fixed != fixed || emitted[v.entry.ai] {
				continue
			}
			if !v.entry.dlAttr {
				return "", false
			}
			b.WriteString(sep + v.entry.ai + "=" + uriEscape(v.value, true))
			sep = "&"
			emitted[v.entry.ai] = true
		}
	}
	return b.String(), true
}
