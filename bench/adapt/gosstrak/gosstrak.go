// Package gosstrak runs iomz/gosstrak v0.0.0-20260819013107-ac7b683c7c9f, whose tdt package decodes SGTIN-96,
// SSCC-96, GRAI-96 and GIAI-96.
package gosstrak

import (
	"encoding/hex"

	"github.com/iomz/gosstrak/tdt"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

type input struct {
	core *tdt.Core
	b    []byte
	ok   bool
}

func Prepare(c map[string]any) any {
	b, err := hex.DecodeString(answer.Value(c))
	return input{tdt.NewCore(), b, err == nil}
}

// pc is the protocol control word 3000: the bank holds an EPC (toggle bit zero, TDS 2.3 section 15.2).
var pc = []byte{0x30, 0x00}

func Run(in any) any {
	i, _ := in.(input)
	if !i.ok {
		return answer.Invalid
	}
	uri, err := i.core.Translate(pc, i.b)
	if err != nil || uri == "" {
		return answer.Invalid
	}
	return uri
}
