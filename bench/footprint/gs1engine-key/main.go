package main

import (
	"github.com/ZhijieGears/tagdata/bench/adapt/gs1engine"
	"github.com/ZhijieGears/tagdata/bench/footprint/measure/cheap"
)

func main() { cheap.RunC("GS1 标识代码", gs1engine.PrepareKey, gs1engine.Key) }
