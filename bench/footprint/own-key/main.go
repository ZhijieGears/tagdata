package main

import (
	"github.com/ZhijieGears/tagdata/bench/adapt/own"
	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() { measure.Run("GS1 标识代码", own.Prepare, own.Key) }
