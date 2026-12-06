package compare

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/tagdata/internal/casejson"

	"github.com/ZhijieGears/tagdata/bench/adapt/adippel"
	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
	"github.com/ZhijieGears/tagdata/bench/adapt/galenzo"
	"github.com/ZhijieGears/tagdata/bench/adapt/gosstrak"
	"github.com/ZhijieGears/tagdata/bench/adapt/gs1engine"
	"github.com/ZhijieGears/tagdata/bench/adapt/own"
	"github.com/ZhijieGears/tagdata/bench/adapt/pn532"
	"github.com/ZhijieGears/tagdata/bench/adapt/solatyolo"
	"github.com/ZhijieGears/tagdata/bench/adapt/tagcode"
	"github.com/ZhijieGears/tagdata/bench/cases"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

func same(want func(map[string]any) string) func(got any, k map[string]any) bool {
	return func(got any, k map[string]any) bool { return got == want(k) }
}

// Only GS1 标识代码 has two candidates that pass every case, so only its candidates have footprint programs (launchpad
// docs/platform/gears.md section 2.3: a part is timed when two or more candidates pass fit).
var Parts = []Part{
	{Name: "AI 元素串", Check: same(answer.WantAI), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.AI},
		{Name: "GS1 Barcode Syntax Engine@cgo", Prepare: gs1engine.Prepare, Run: gs1engine.AI},
		{Name: "galenzo17/gs1-go", Prepare: galenzo.Prepare, Run: galenzo.AI},
		{Name: "adippel/gs1engine-go", Prepare: adippel.Prepare, Run: adippel.AI},
		{Name: "SolaTyolo/go-gs1", Prepare: solatyolo.Prepare, Run: solatyolo.AI},
	}},
	{Name: "GS1 数字链接 URI", Check: same(answer.WantDL), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.DL},
		{Name: "GS1 Barcode Syntax Engine@cgo", Prepare: gs1engine.Prepare, Run: gs1engine.DL},
	}},
	{Name: "GS1 标识代码", Check: same(answer.WantKey), Candidates: []Candidate{
		{Name: Own, Footprint: "own-key", Prepare: own.Prepare, Run: own.Key},
		{Name: "GS1 Barcode Syntax Engine@cgo", Footprint: "gs1engine-key", Prepare: gs1engine.PrepareKey, Run: gs1engine.Key},
		{Name: "galenzo17/gs1-go", Footprint: "galenzo-key", Prepare: galenzo.PrepareKey, Run: galenzo.Key},
		{Name: "SolaTyolo/go-gs1", Footprint: "solatyolo-key", Prepare: solatyolo.PrepareKey, Run: solatyolo.Key},
	}},
	{Name: "UDI", Check: same(answer.WantUDI), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.UDI},
	}},
	{Name: "EPC 二进制", Check: same(answer.WantPureIdentity), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.EPC},
		{Name: "intel/rsp-sw-toolkit-im-suite-tagcode", Prepare: tagcode.Prepare, Run: tagcode.Run},
		{Name: "iomz/gosstrak", Prepare: gosstrak.Prepare, Run: gosstrak.Run},
	}},
	{Name: "EPC 二进制（TDS 2.x 的“+”与“++”方案）", Check: same(answer.WantDigitalLink), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.EPCPlus},
	}},
	{Name: "EPC 与 GS1 数据", Check: same(answer.WantPureIdentity), Candidates: []Candidate{
		{Name: Own, Prepare: own.Prepare, Run: own.GS1EPC},
	}},
	{Name: "NDEF 消息", Check: same(answer.WantNDEFMessage), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareValue, Run: own.NDEFMessage},
		{Name: "ZaparooProject/go-pn532", Prepare: pn532.Prepare, Run: pn532.Message},
	}},
	{Name: "NDEF 记录类型", Check: same(answer.WantNDEFContent), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareValue, Run: own.NDEFContent},
		{Name: "ZaparooProject/go-pn532", Prepare: pn532.Prepare, Run: pn532.Content},
	}},
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any, echo []string) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k, echo)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}
