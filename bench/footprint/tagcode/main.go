package main

import (
	"github.com/intel/rsp-sw-toolkit-im-suite-tagcode/epc"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = epc.SGTINToPureURI(v) })
}
