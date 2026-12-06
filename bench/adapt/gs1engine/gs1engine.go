// Package gs1engine runs the GS1 Barcode Syntax Engine 1.4.1 through cgo (bench/gs1engine).
package gs1engine

import (
	"slices"
	"strings"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
	"github.com/ZhijieGears/tagdata/bench/gs1engine"
)

type input struct {
	e     *gs1engine.Engine
	value string
}

// Each case has its own context: the GS1 Barcode Syntax Engine 1.4.1 keeps the last value read in it
// (gs1encoders.h gs1_encoder).
func Prepare(c map[string]any) any { return input{gs1engine.New(), answer.Value(c)} }

func AI(in any) any {
	i, _ := in.(input)
	b, _, ok := i.e.Read(i.value, "")
	return answer.IfValid(ok, b)
}

func DL(in any) any {
	i, _ := in.(input)
	b, uri, ok := i.e.Read(i.value, "")
	return answer.IfValid(ok, b+" "+uri)
}

// KeyAIs are the AIs each key of checkGs1Key is the value of (GS1 General Specifications section 3).
var KeyAIs = map[string]string{
	"gtin": "01", "sscc": "00", "gln": "414", "grai": "8003", "giai": "8004", "gsrn": "8018",
	"gdti": "253", "ginc": "401", "gsin": "402", "gcn": "255", "cpid": "8010", "gmn": "8013",
}

// Normalized trims a key and pads a GTIN of 8, 12 or 13 digits to 14, as AI (01) holds it (GS1 General
// Specifications section 3.3.2).
func Normalized(key, v string) string {
	v = strings.TrimSpace(v)
	if key == "gtin" && slices.Contains([]int{8, 12, 13}, len(v)) {
		v = strings.Repeat("0", 14-len(v)) + v
	}
	return v
}

type keyInput struct {
	e          *gs1engine.Engine
	normalized string
	bracketed  string
}

func PrepareKey(c map[string]any) any {
	key := answer.Str(answer.Params(c), "key")
	v := Normalized(key, answer.Value(c))
	return keyInput{gs1engine.New(), v, "(" + KeyAIs[key] + ")" + v}
}

func Key(in any) any {
	i, _ := in.(keyInput)
	if i.normalized == "" {
		return answer.Invalid
	}
	_, _, ok := i.e.Read(i.bracketed, "")
	return answer.IfValid(ok, i.normalized)
}
