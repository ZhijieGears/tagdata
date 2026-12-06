package main

import (
	"github.com/ZhijieGears/tagdata/bench/adapt/solatyolo"
	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() { measure.Run("GS1 标识代码", solatyolo.PrepareKey, solatyolo.Key) }
