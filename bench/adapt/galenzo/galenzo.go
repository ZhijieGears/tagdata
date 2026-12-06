// Package galenzo runs galenzo17/gs1-go v0.1.1-0.20261113204946-298cecd512e1.
package galenzo

import (
	gs1 "github.com/galenzo17/gs1-go"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
	"github.com/ZhijieGears/tagdata/bench/adapt/gs1engine"
)

func Prepare(c map[string]any) any { return answer.Value(c) }

// gs1-go v0.1.1-0.20261113204946-298cecd512e1 checks associations and check digits only when asked (ParseOptions).
func AI(in any) any {
	v, _ := in.(string)
	b, err := gs1.ParseWithOptions(v, gs1.ParseOptions{ValidateAssociations: true, ValidateCheckDigits: true})
	if err != nil {
		return answer.Invalid
	}
	pairs := make([][2]string, len(b.Elements))
	for i, e := range b.Elements {
		pairs[i] = [2]string{e.AI, e.Value}
	}
	return answer.Bracketed(pairs)
}

var checks = map[string]func(string) error{
	"gtin": gs1.ValidateGTIN, "sscc": gs1.ValidateSSCC, "gln": gs1.ValidateGLN, "gsin": gs1.ValidateGSIN,
	"gsrn": gs1.ValidateGSRN,
}

type keyInput struct {
	check func(string) error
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
	return answer.IfValid(i.check(i.v) == nil, i.v)
}
