package main

import (
	"github.com/ZaparooProject/go-pn532/pkg/ndef"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		var m ndef.Message
		_, _ = m.Unmarshal([]byte(v))
	})
}
