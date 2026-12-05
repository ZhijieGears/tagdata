package data

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/tagdata/ops"
)

// The GS1 Barcode Syntax Dictionary (https://github.com/gs1/gs1-syntax-dictionary, Apache License 2.0) is
// released as dated tags. The code lists of AIDC media types (AI 7241) and package types (AI 7041) are kept in the
// linters of the GS1 Barcode Syntax Engine (https://github.com/gs1/gs1-syntax-engine, Apache License 2.0).
const (
	dictionaryTag = "2026-01-27"
	engineTag     = "1.4.1"
)

var gs1syntax = build.Recipe{
	License: "Apache-2.0",
	Attribution: "GS1 Barcode Syntax Dictionary " + dictionaryTag + " and the code lists of the GS1 Barcode Syntax " +
		"Engine " + engineTag + " (lint_mediatype.c, lint_packagetype.c), Copyright GS1 AISBL, the BWIPP project and " +
		"the Zint project, licensed under the Apache License 2.0, whose text is included in the package " +
		"(https://github.com/gs1/gs1-syntax-dictionary, https://github.com/gs1/gs1-syntax-engine)",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		dict := "https://raw.githubusercontent.com/gs1/gs1-syntax-dictionary/" + dictionaryTag + "/"
		engine := "https://raw.githubusercontent.com/gs1/gs1-syntax-engine/" + engineTag + "/src/c-lib/syntax/"
		return map[string]string{
			"LICENSE":                   dict + "LICENSE",
			"gs1-syntax-dictionary.txt": dict + "gs1-syntax-dictionary.txt",
			"lint_mediatype.c":          engine + "lint_mediatype.c",
			"lint_packagetype.c":        engine + "lint_packagetype.c",
		}
	},
	Build: buildGS1Syntax,
}

var GS1SyntaxColumns = []string{"kind", "key", "flags", "spec", "attrs", "title", "value"}

func buildGS1Syntax(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	read := func(name string) (string, error) {
		b, err := sources.ReadFile(name)
		return string(b), err
	}
	license, err := read("LICENSE")
	if err != nil {
		return fail(err)
	}
	dict, err := read("gs1-syntax-dictionary.txt")
	if err != nil {
		return fail(err)
	}
	entries, err := DictionaryEntries(dict)
	if err != nil {
		return fail(err)
	}
	media, err := read("lint_mediatype.c")
	if err != nil {
		return fail(err)
	}
	mediaTypes, err := MediaTypes(media)
	if err != nil {
		return fail(err)
	}
	pkg, err := read("lint_packagetype.c")
	if err != nil {
		return fail(err)
	}
	packageTypes, err := PackageTypes(pkg)
	if err != nil {
		return fail(err)
	}
	release := "dictionary " + dictionaryTag + ", engine " + engineTag
	if _, err := ops.NewGS1Dictionary(release, entries, mediaTypes, packageTypes); err != nil {
		return fail(err)
	}
	row := func(values map[string]string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values}
	}
	rows := []datapack.Row{
		row(map[string]string{"kind": "license", "value": license}),
		row(map[string]string{"kind": "release", "value": release}),
	}
	for _, e := range entries {
		rows = append(rows, row(map[string]string{
			"kind": "ai", "key": e.AI, "flags": e.Flags, "spec": e.Spec, "attrs": e.Attrs, "title": e.Title,
		}))
	}
	for _, m := range mediaTypes {
		rows = append(rows, row(map[string]string{"kind": "mediatype", "key": m}))
	}
	for _, p := range packageTypes {
		rows = append(rows, row(map[string]string{"kind": "packagetype", "key": p}))
	}
	return datapack.Meta{Columns: GS1SyntaxColumns, Keys: map[string][]string{}}, rows, nil
}

const flagChars = "*!?\"$%&'()+,-./:;<=>@[\\]^_`{|}~"

// The GS1 Barcode Syntax Dictionary 2026-01-27 writes one line "AIs [Flags] Specification [Attributes...] [# Title]"
// per AI or range of AIs such as 3100-3105.
func DictionaryEntries(text string) ([]ops.GS1Entry, error) {
	var out []ops.GS1Entry
	for n, line := range strings.Split(text, "\n") {
		line, title, _ := strings.Cut(line, "#")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		bad := fmt.Errorf("gs1-syntax-dictionary.txt line %d: %q", n+1, line)
		first, last, isRange := strings.Cut(fields[0], "-")
		if !isRange {
			last = first
		}
		lo, err1 := strconv.Atoi(first)
		hi, err2 := strconv.Atoi(last)
		if err1 != nil || err2 != nil || len(first) != len(last) || hi < lo {
			return nil, bad
		}
		fields = fields[1:]
		flags := ""
		if len(fields) > 0 && strings.Trim(fields[0], flagChars) == "" {
			flags, fields = fields[0], fields[1:]
		}
		var spec, attrs []string
		for _, f := range fields {
			if len(attrs) == 0 && strings.ContainsRune("NXYZ[", rune(f[0])) {
				spec = append(spec, f)
			} else {
				attrs = append(attrs, f)
			}
		}
		if len(spec) == 0 {
			return nil, bad
		}
		for ai := lo; ai <= hi; ai++ {
			out = append(out, ops.GS1Entry{
				AI: fmt.Sprintf("%0*d", len(first), ai), Flags: flags, Spec: strings.Join(spec, " "),
				Attrs: strings.Join(attrs, " "), Title: strings.TrimSpace(title),
			})
		}
	}
	return out, nil
}

var (
	bitsPattern   = regexp.MustCompile(`0b([01]{8})`)
	stringPattern = regexp.MustCompile(`"([0-9A-Z]{1,3})"`)
)

// MediaTypes reads the bit field of valid codes 00 to 99, the bits of each byte from the most significant, as
// lint_mediatype.c of the GS1 Barcode Syntax Engine 1.4.1 writes it for C23 compilers.
func MediaTypes(src string) ([]string, error) {
	start := strings.Index(src, "static const uint8_t mediatypes[]")
	end := strings.Index(src[max(start, 0):], "#else")
	if start < 0 || end < 0 {
		return nil, errors.New("lint_mediatype.c: no mediatypes bit field")
	}
	var out []string
	bit := 0
	for _, m := range bitsPattern.FindAllStringSubmatch(src[start:start+end], -1) {
		for _, c := range m[1] {
			if c == '1' {
				out = append(out, fmt.Sprintf("%02d", bit))
			}
			bit++
		}
	}
	if bit < 100 || len(out) == 0 {
		return nil, errors.New("lint_mediatype.c: the bit field does not cover 00 to 99")
	}
	return out, nil
}

// PackageTypes reads the codes of the packagetypes array in lint_packagetype.c of the GS1 Barcode Syntax Engine 1.4.1.
func PackageTypes(src string) ([]string, error) {
	start := strings.Index(src, "packagetypes[][4] = {")
	end := strings.Index(src[max(start, 0):], "};")
	if start < 0 || end < 0 {
		return nil, errors.New("lint_packagetype.c: no packagetypes array")
	}
	var out []string
	for _, m := range stringPattern.FindAllStringSubmatch(src[start:start+end], -1) {
		out = append(out, m[1])
	}
	if len(out) == 0 {
		return nil, errors.New("lint_packagetype.c: no package types")
	}
	return out, nil
}

func GS1Of(p *datapack.Pack) (*ops.GS1Dictionary, error) {
	release := ""
	var entries []ops.GS1Entry
	var media, pkg []string
	for r := range p.Rows() {
		switch p.Value(r, "kind") {
		case "release":
			release = p.Value(r, "value")
		case "ai":
			entries = append(entries, ops.GS1Entry{
				AI: p.Value(r, "key"), Flags: p.Value(r, "flags"), Spec: p.Value(r, "spec"),
				Attrs: p.Value(r, "attrs"), Title: p.Value(r, "title"),
			})
		case "mediatype":
			media = append(media, p.Value(r, "key"))
		case "packagetype":
			pkg = append(pkg, p.Value(r, "key"))
		}
	}
	if release == "" {
		return nil, errors.New("gs1syntax: no release")
	}
	return ops.NewGS1Dictionary(release, entries, media, pkg)
}
