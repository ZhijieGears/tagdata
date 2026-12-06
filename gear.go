package tagdata

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/tagdata/data"
	"github.com/ZhijieGears/tagdata/gen"
	"github.com/ZhijieGears/tagdata/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	now func() time.Time
	gs1 func() (gs1Dictionary, error)
}

// gs1Dictionary is the gs1syntax load unit (launchpad docs/platform/performance.md section 2): the dictionary built
// from the package, or why it is missing.
type gs1Dictionary struct {
	d       *ops.GS1Dictionary
	missing error
}

var _ gen.Handler = (*Gear)(nil)

// New builds the Gear and its load units (launchpad docs/platform/performance.md section 2): the gs1syntax package
// with the dictionary built from it, and the tables of the operations.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	packs, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	g := &Gear{now: time.Now, gs1: gearkit.Unit(units, "gs1syntax", func() (gs1Dictionary, error) {
		p, err := packs.Get("gs1syntax")
		if errors.Is(err, datapack.ErrMissing) {
			return gs1Dictionary{missing: err}, nil
		}
		if err != nil {
			return gs1Dictionary{}, err
		}
		d, err := data.GS1Of(p)
		return gs1Dictionary{d: d}, err
	})}
	for _, u := range ops.Units() {
		gearkit.Unit(units, u.Name, func() (struct{}, error) {
			u.Load()
			return struct{}{}, nil
		})
	}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) dictionary() (*ops.GS1Dictionary, error) {
	d, err := g.gs1()
	if err != nil {
		return nil, err
	}
	return d.d, d.missing
}

func (g *Gear) ParseGs1(_ context.Context, req *gen.ParseGs1Request) (*gen.ParseGs1OK, error) {
	d, err := g.dictionary()
	if err != nil {
		return nil, err
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	today := g.now()
	out := make([]gen.Gs1Result, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseGS1(d, v, stem, today)
	}
	return &gen.ParseGs1OK{Results: out}, nil
}

func (g *Gear) CheckGs1Key(_ context.Context, req *gen.CheckGs1KeyRequest) (*gen.CheckGs1KeyOK, error) {
	d, err := g.dictionary()
	if err != nil {
		return nil, err
	}
	out := make([]gen.Gs1KeyResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.CheckGS1Key(d, req.Key, v)
	}
	return &gen.CheckGs1KeyOK{Results: out}, nil
}

func (g *Gear) ParseUdi(_ context.Context, req *gen.ParseUdiRequest) (*gen.ParseUdiOK, error) {
	d, err := g.dictionary()
	if err != nil {
		return nil, err
	}
	today := g.now()
	out := make([]gen.UdiResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseUDI(d, v, today)
	}
	return &gen.ParseUdiOK{Results: out}, nil
}

func (g *Gear) ParseEpc(_ context.Context, req *gen.ParseEpcRequest) (*gen.ParseEpcOK, error) {
	d, err := g.dictionary()
	if err != nil {
		return nil, err
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	cp := req.CompanyPrefixLength.Or(0)
	today := g.now()
	out := make([]gen.EpcResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseEPC(d, v, stem, cp, today)
	}
	return &gen.ParseEpcOK{Results: out}, nil
}

func (g *Gear) EncodeEpc(_ context.Context, req *gen.EncodeEpcRequest) (*gen.EncodeEpcOK, error) {
	d, err := g.dictionary()
	if err != nil {
		return nil, err
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	today := g.now()
	coding := string(req.Coding.Or(""))
	filter := req.Filter.Or(0)
	cp := req.CompanyPrefixLength.Or(0)
	out := make([]gen.EpcResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.EncodeEPC(d, v, coding, filter, cp, stem, today)
	}
	return &gen.EncodeEpcOK{Results: out}, nil
}

func (g *Gear) ParseNdef(_ context.Context, req *gen.ParseNdefRequest) (*gen.ParseNdefOK, error) {
	container := req.Container.Or(gen.ParseNdefRequestContainerMessage)
	out := make([]gen.NdefResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseNDEF(v, container)
	}
	return &gen.ParseNdefOK{Results: out}, nil
}

func (g *Gear) EncodeNdef(_ context.Context, req *gen.EncodeNdefRequest) (*gen.EncodeNdefOK, error) {
	out := make([]gen.NdefEncodeResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.EncodeNDEF(v)
	}
	return &gen.EncodeNdefOK{Results: out}, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
