package ops

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// GS1Entry is one AI of the GS1 Barcode Syntax Dictionary: its flags, the specification of its components, the
// attributes and the title, as the dictionary writes them.
type GS1Entry struct {
	AI, Flags, Spec, Attrs, Title string
}

type gs1Component struct {
	cset     byte
	min, max int
	optional bool
	linters  []string
	checks   []gs1Linter
	names    []string
}

type gs1AI struct {
	ai     string
	title  string
	fixed  bool
	dlAttr bool
	parts  []gs1Component
	req    [][][]string
	ex     [][]string
	min    int
	max    int
}

// GS1Dictionary is the GS1 Barcode Syntax Dictionary with the code lists its linters check against.
type GS1Dictionary struct {
	Release      string
	ais          map[string]*gs1AI
	lengthOf     map[string]int
	dlSequences  map[string]bool
	dlKeys       []string
	dlSeqsOfKey  map[string][][]string
	mediaTypes   map[string]bool
	packageTypes map[string]bool
}

func NewGS1Dictionary(release string, entries []GS1Entry, mediaTypes, packageTypes []string) (*GS1Dictionary, error) {
	d := &GS1Dictionary{
		Release: release, ais: map[string]*gs1AI{}, lengthOf: map[string]int{}, dlSequences: map[string]bool{},
		dlSeqsOfKey: map[string][][]string{}, mediaTypes: map[string]bool{}, packageTypes: map[string]bool{},
	}
	for _, m := range mediaTypes {
		d.mediaTypes[m] = true
	}
	for _, p := range packageTypes {
		d.packageTypes[p] = true
	}
	linters := gs1Linters()
	for _, e := range entries {
		a, err := parseGS1Entry(e, linters)
		if err != nil {
			return nil, fmt.Errorf("AI %s: %w", e.AI, err)
		}
		if l, ok := d.lengthOf[a.ai[:2]]; ok && l != len(a.ai) {
			return nil, fmt.Errorf("AI %s: AIs starting %s have %d digits", a.ai, a.ai[:2], l)
		}
		d.lengthOf[a.ai[:2]] = len(a.ai)
		d.ais[a.ai] = a
		for _, tok := range strings.Fields(e.Attrs) {
			if tok != "dlpkey" && !strings.HasPrefix(tok, "dlpkey=") {
				continue
			}
			d.dlKeys = append(d.dlKeys, a.ai)
			alternatives := []string{""}
			if q, ok := strings.CutPrefix(tok, "dlpkey="); ok {
				alternatives = strings.Split(q, "|")
			}
			for _, alt := range alternatives {
				var qualifiers []string
				if alt != "" {
					qualifiers = strings.Split(alt, ",")
				}
				for mask := 0; mask < 1<<len(qualifiers); mask++ {
					seq := []string{a.ai}
					for i, q := range qualifiers {
						if mask&(1<<i) != 0 {
							seq = append(seq, q)
						}
					}
					if !d.dlSequences[strings.Join(seq, " ")] {
						d.dlSequences[strings.Join(seq, " ")] = true
						d.dlSeqsOfKey[a.ai] = append(d.dlSeqsOfKey[a.ai], seq)
					}
				}
			}
		}
	}
	if len(d.ais) == 0 {
		return nil, fmt.Errorf("the dictionary has no AIs")
	}
	for _, seqs := range d.dlSeqsOfKey {
		slices.SortFunc(seqs, func(a, b []string) int { return strings.Compare(strings.Join(a, " "), strings.Join(b, " ")) })
	}
	return d, nil
}

func parseGS1Entry(e GS1Entry, linters map[string]gs1Linter) (*gs1AI, error) {
	if len(e.AI) < 2 || len(e.AI) > 4 || !allDigits(e.AI) {
		return nil, fmt.Errorf("not an AI")
	}
	a := &gs1AI{ai: e.AI, title: e.Title, fixed: strings.Contains(e.Flags, "*"), dlAttr: strings.Contains(e.Flags, "?")}
	for _, tok := range strings.Fields(e.Spec) {
		c, err := parseGS1Component(tok, linters)
		if err != nil {
			return nil, err
		}
		if len(a.parts) > 0 && a.parts[len(a.parts)-1].optional && !c.optional {
			return nil, fmt.Errorf("mandatory component %q after an optional one", tok)
		}
		a.parts = append(a.parts, c)
		a.max += c.max
		if !c.optional {
			a.min += c.min
		}
	}
	if len(a.parts) == 0 {
		return nil, fmt.Errorf("no components")
	}
	for _, tok := range strings.Fields(e.Attrs) {
		switch {
		case strings.HasPrefix(tok, "req="):
			var groups [][]string
			for _, g := range strings.Split(tok[4:], ",") {
				groups = append(groups, strings.Split(g, "+"))
			}
			a.req = append(a.req, groups)
		case strings.HasPrefix(tok, "ex="):
			a.ex = append(a.ex, strings.Split(tok[3:], ","))
		case tok == "dlpkey" || strings.HasPrefix(tok, "dlpkey="):
		default:
			return nil, fmt.Errorf("unknown attribute %q", tok)
		}
	}
	return a, nil
}

func parseGS1Component(tok string, linters map[string]gs1Linter) (gs1Component, error) {
	var c gs1Component
	typ, names, _ := strings.Cut(tok, ",")
	if strings.HasPrefix(typ, "[") && strings.HasSuffix(typ, "]") {
		c.optional = true
		typ = typ[1 : len(typ)-1]
	}
	if len(typ) < 2 || !strings.ContainsRune("NXYZ", rune(typ[0])) {
		return c, fmt.Errorf("component %q", tok)
	}
	c.cset = typ[0]
	n, variable := strings.CutPrefix(typ[1:], "..")
	max, err := strconv.Atoi(n)
	if err != nil || max < 1 {
		return c, fmt.Errorf("component %q", tok)
	}
	c.min, c.max = max, max
	if variable {
		c.min = 1
	}
	cset := csetLinter(c.cset)
	c.checks = []gs1Linter{func(_ *GS1Dictionary, s string) *lintErr { return cset(s) }}
	c.names = []string{csetName(c.cset)}
	if names != "" {
		c.linters = strings.Split(names, ",")
		for _, l := range c.linters {
			check, ok := linters[l]
			if !ok {
				return c, fmt.Errorf("unknown linter %q", l)
			}
			c.checks = append(c.checks, check)
			c.names = append(c.names, l)
		}
	}
	return c, nil
}

// lookupRaw finds the AI at the start of data written without brackets: the first two digits of an AI give its
// length (GS1 General Specifications, figure 5.10.1-2).
func (d *GS1Dictionary) lookupRaw(data string) *gs1AI {
	if len(data) < 2 || !allDigits(data[:2]) {
		return nil
	}
	l, ok := d.lengthOf[data[:2]]
	if !ok || len(data) < l {
		return nil
	}
	return d.ais[data[:l]]
}

func (d *GS1Dictionary) isDLKey(ai string) bool { return d.dlSequences[ai] }

func matchesPattern(pattern, ai string) bool {
	if len(pattern) != len(ai) {
		return false
	}
	for i := 0; i < len(pattern); i++ {
		if pattern[i] != 'n' && pattern[i] != ai[i] {
			return false
		}
	}
	return true
}

// DLKeys lists the AIs that are GS1 Digital Link primary keys.
func (d *GS1Dictionary) DLKeys() []string { return slices.Clone(d.dlKeys) }
