package own

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/tagdata"
	"github.com/ZhijieGears/tagdata/data"
	"github.com/ZhijieGears/tagdata/gen"
	"github.com/ZhijieGears/tagdata/ops"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

var Today = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

var Dictionary = sync.OnceValue(func() *ops.GS1Dictionary {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "gears", "bench", "tagdata")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	if err := datapack.Install(dir, tagdata.Manifest); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, "gs1syntax.gpk")
	if err != nil {
		panic(err)
	}
	d, err := data.GS1Of(p)
	if err != nil {
		panic(err)
	}
	return d
})

type input struct {
	d     *ops.GS1Dictionary
	value string
	key   gen.CheckGs1KeyRequestKey
	cp    int
}

func Prepare(c map[string]any) any {
	return input{
		d: Dictionary(), value: answer.Value(c), cp: answer.Int(c, "company_prefix_length"),
		key: gen.CheckGs1KeyRequestKey(answer.Str(answer.Params(c), "key")),
	}
}

func AI(in any) any {
	i, _ := in.(input)
	r := ops.ParseGS1(i.d, i.value, ops.CanonicalStem, Today)
	return answer.IfValid(r.Valid, r.Bracketed.Value)
}

func DL(in any) any {
	i, _ := in.(input)
	r := ops.ParseGS1(i.d, i.value, ops.CanonicalStem, Today)
	return answer.IfValid(r.Valid, r.Bracketed.Value+" "+r.DigitalLink.Value)
}

func Key(in any) any {
	i, _ := in.(input)
	r := ops.CheckGS1Key(i.d, i.key, i.value)
	return answer.IfValid(r.Valid, r.Normalized.Value)
}

func UDI(in any) any {
	i, _ := in.(input)
	r := ops.ParseUDI(i.d, i.value, Today)
	date := func(o gen.OptDate) string {
		if !o.Set {
			return ""
		}
		return o.Value.Format(time.DateOnly)
	}
	return answer.UDI(r.Valid, r.Di.Value, r.Lot.Value, r.Serial.Value, date(r.Expiry), r.ExpiryMonth.Value,
		date(r.Manufactured), r.Donation.Value)
}

func EPC(in any) any {
	i, _ := in.(input)
	r := ops.ParseEPC(i.d, i.value, ops.CanonicalStem, 0, Today)
	return answer.IfValid(r.Valid, r.PureIdentity.Value)
}

func EPCPlus(in any) any {
	i, _ := in.(input)
	r := ops.ParseEPC(i.d, i.value, ops.CanonicalStem, 0, Today)
	return answer.IfValid(r.Valid, r.DigitalLink.Value)
}

func GS1EPC(in any) any {
	i, _ := in.(input)
	r := ops.EncodeEPC(i.d, i.value, "", 0, i.cp, ops.CanonicalStem, Today)
	return answer.IfValid(r.Valid, r.PureIdentity.Value)
}

func NDEFMessage(in any) any {
	i, _ := in.(input)
	r := ops.ParseNDEF(i.value, gen.ParseNdefRequestContainerMessage)
	return answer.IfValid(r.Valid, answer.NDEFFields(r.Records))
}

func NDEFContent(in any) any {
	i, _ := in.(input)
	r := ops.ParseNDEF(i.value, gen.ParseNdefRequestContainerMessage)
	return answer.IfValid(r.Valid, answer.NDEFContent(r.Records))
}

func PrepareValue(c map[string]any) any { return input{value: answer.Value(c)} }
