package main

import (
	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
	"github.com/ZhijieGears/tagdata/bench/gs1engine"
)

func main() {
	e := gs1engine.New()
	measure.Run(func(v string) { e.Read(v) })
}
