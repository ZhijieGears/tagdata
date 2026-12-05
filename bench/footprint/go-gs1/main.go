package main

import (
	gs1 "github.com/SolaTyolo/go-gs1"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		if p, err := gs1.Parse(v); err == nil {
			_ = gs1.ValidateCheckDigits(p)
		}
		_ = gs1.IsGTIN(v)
	})
}
