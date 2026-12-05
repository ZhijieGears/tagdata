package main

import (
	gs1 "github.com/adippel/gs1engine-go"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _, _ = gs1.ParseMessage(v) }) }
