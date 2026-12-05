package main

import (
	"github.com/iomz/gosstrak/tdt"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() {
	c := tdt.NewCore()
	measure.Run(func(v string) { _, _ = c.Translate([]byte{0x30, 0x00}, []byte(v)) })
}
