// Package solatyolo runs SolaTyolo/go-gs1 v0.0.0-20260624061613-461d776e8c02.
package solatyolo

import (
	gs1 "github.com/SolaTyolo/go-gs1"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
	"github.com/ZhijieGears/tagdata/bench/adapt/gs1engine"
)

func Prepare(c map[string]any) any { return answer.Value(c) }

// go-gs1 v0.0.0-20260624061613-461d776e8c02 checks the check digits of GTIN, SSCC and GSIN only when asked
// (ValidateCheckDigits).
func AI(in any) any {
	v, _ := in.(string)
	p, err := gs1.Parse(v)
	if err != nil || gs1.ValidateCheckDigits(p) != nil {
		return answer.Invalid
	}
	pairs := make([][2]string, len(p.Elements))
	for i, e := range p.Elements {
		pairs[i] = [2]string{e.AI, e.Value}
	}
	return answer.Bracketed(pairs)
}

func numericKey(n int) func(string) bool {
	return func(v string) bool { return len(v) == n && gs1.IsNumericKey(v) }
}

// go-gs1 checks GLN and GSRN only as numeric keys (IsNumericKey) of their length (GS1 General Specifications
// sections 3.4.2 and 3.9.10).
var checks = map[string]func(string) bool{
	"gtin": gs1.IsGTIN, "sscc": gs1.IsSSCC, "gsin": gs1.IsGSIN, "gln": numericKey(13), "gsrn": numericKey(18),
}

type keyInput struct {
	check func(string) bool
	v     string
}

func PrepareKey(c map[string]any) any {
	key := answer.Str(answer.Params(c), "key")
	return keyInput{checks[key], gs1engine.Normalized(key, answer.Value(c))}
}

func Key(in any) any {
	i, _ := in.(keyInput)
	if i.check == nil {
		return "unsupported"
	}
	return answer.IfValid(i.check(i.v), i.v)
}
