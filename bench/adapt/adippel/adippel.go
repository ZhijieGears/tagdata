// Package adippel runs adippel/gs1engine-go v0.0.0-20250728075934-6f3a29a836d6.
package adippel

import (
	gs1 "github.com/adippel/gs1engine-go"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

func Prepare(c map[string]any) any { return answer.Value(c) }

func AI(in any) any {
	v, _ := in.(string)
	m, err := gs1.ParseMessage(v)
	if err != nil {
		return answer.Invalid
	}
	pairs := make([][2]string, len(m.Elements))
	for i, e := range m.Elements {
		pairs[i] = [2]string{e.AI, e.DataField}
	}
	return answer.Bracketed(pairs)
}
