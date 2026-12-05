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
	now        func() time.Time
	gs1        *ops.GS1Dictionary
	gs1Missing error
}

var _ gen.Handler = (*Gear)(nil)

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	g := &Gear{now: time.Now}
	switch p, err := s.Get("gs1syntax"); {
	case errors.Is(err, datapack.ErrMissing):
		g.gs1Missing = err
	case err != nil:
		return nil, err
	default:
		if g.gs1, err = data.GS1Of(p); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) ParseGs1(_ context.Context, req *gen.ParseGs1Request) (*gen.ParseGs1OK, error) {
	if g.gs1 == nil {
		return nil, g.gs1Missing
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	today := g.now()
	out := make([]gen.Gs1Result, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseGS1(g.gs1, v, stem, today)
	}
	return &gen.ParseGs1OK{Results: out}, nil
}

func (g *Gear) CheckGs1Key(_ context.Context, req *gen.CheckGs1KeyRequest) (*gen.CheckGs1KeyOK, error) {
	if g.gs1 == nil {
		return nil, g.gs1Missing
	}
	out := make([]gen.Gs1KeyResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.CheckGS1Key(g.gs1, req.Key, v)
	}
	return &gen.CheckGs1KeyOK{Results: out}, nil
}

func (g *Gear) ParseUdi(_ context.Context, req *gen.ParseUdiRequest) (*gen.ParseUdiOK, error) {
	if g.gs1 == nil {
		return nil, g.gs1Missing
	}
	today := g.now()
	out := make([]gen.UdiResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseUDI(g.gs1, v, today)
	}
	return &gen.ParseUdiOK{Results: out}, nil
}

func (g *Gear) ParseEpc(_ context.Context, req *gen.ParseEpcRequest) (*gen.ParseEpcOK, error) {
	if g.gs1 == nil {
		return nil, g.gs1Missing
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	cp := req.CompanyPrefixLength.Or(0)
	today := g.now()
	out := make([]gen.EpcResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.ParseEPC(g.gs1, v, stem, cp, today)
	}
	return &gen.ParseEpcOK{Results: out}, nil
}

func (g *Gear) EncodeEpc(_ context.Context, req *gen.EncodeEpcRequest) (*gen.EncodeEpcOK, error) {
	if g.gs1 == nil {
		return nil, g.gs1Missing
	}
	stem := req.DigitalLinkStem.Or(ops.CanonicalStem)
	today := g.now()
	coding := string(req.Coding.Or(""))
	filter := req.Filter.Or(0)
	cp := req.CompanyPrefixLength.Or(0)
	out := make([]gen.EpcResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.EncodeEPC(g.gs1, v, coding, filter, cp, stem, today)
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
