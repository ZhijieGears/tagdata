package main

import (
	"github.com/ZhijieGears/tagdata/bench/adapt/galenzo"
	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() { measure.Run("GS1 标识代码", galenzo.PrepareKey, galenzo.Key) }
