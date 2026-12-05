package main

import (
	"time"

	"github.com/ZhijieGears/tagdata/gen"
	"github.com/ZhijieGears/tagdata/ops"

	"github.com/ZhijieGears/tagdata/bench/footprint/measure"
	"github.com/ZhijieGears/tagdata/bench/packs"
)

func main() {
	d := packs.GS1("..")
	today := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	measure.Run(func(v string) {
		ops.ParseGS1(d, v, ops.CanonicalStem, today)
		ops.CheckGS1Key(d, gen.CheckGs1KeyRequestKeyGtin, v)
		ops.ParseUDI(d, v, today)
		ops.ParseEPC(d, v, ops.CanonicalStem, 0, today)
		ops.EncodeEPC(d, v, "sgtin-96", 0, 7, ops.CanonicalStem, today)
		ops.ParseNDEF(v, gen.ParseNdefRequestContainerMessage)
	})
}
