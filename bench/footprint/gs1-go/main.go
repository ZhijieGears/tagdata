package main

import (
	gs1 "github.com/galenzo17/gs1-go"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		_, _ = gs1.ParseWithOptions(v, gs1.ParseOptions{ValidateAssociations: true, ValidateCheckDigits: true})
		_ = gs1.ValidateGTIN(v)
	})
}
