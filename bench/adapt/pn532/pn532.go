// Package pn532 runs the ndef package of ZaparooProject/go-pn532 v0.29.0: it reads records without chunks and the
// Text and URI payloads.
package pn532

import (
	"encoding/hex"
	"strings"

	"github.com/ZaparooProject/go-pn532/pkg/ndef"

	"github.com/ZhijieGears/tagdata/gen"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

func Prepare(c map[string]any) any { return answer.Value(c) }

var tnfs = [...]gen.NdefTnf{
	gen.NdefTnfEmpty, gen.NdefTnfWellKnown, gen.NdefTnfMedia, gen.NdefTnfAbsoluteURI, gen.NdefTnfExternal,
	gen.NdefTnfUnknown,
}

func records(v string) ([]*ndef.Record, bool) {
	b, err := hex.DecodeString(v)
	if err != nil {
		return nil, false
	}
	var m ndef.Message
	n, err := m.Unmarshal(b)
	if err != nil || n != len(b) {
		return nil, false
	}
	for _, r := range m.Records {
		if int(r.TNF) >= len(tnfs) {
			return nil, false
		}
	}
	return m.Records, true
}

func Message(in any) any {
	v, _ := in.(string)
	recs, ok := records(v)
	if !ok {
		return answer.Invalid
	}
	out := make([]gen.NdefRecord, len(recs))
	for i, r := range recs {
		out[i] = gen.NdefRecord{Tnf: tnfs[r.TNF], Type: r.Type, ID: r.ID, Payload: strings.ToUpper(hex.EncodeToString(r.Payload))}
	}
	return answer.NDEFFields(out)
}

func Content(in any) any {
	v, _ := in.(string)
	recs, ok := records(v)
	if !ok {
		return answer.Invalid
	}
	out := make([]gen.NdefRecord, len(recs))
	for i, r := range recs {
		if r.TNF != ndef.TNFWellKnown {
			continue
		}
		switch r.Type {
		case ndef.TextRecordType:
			t, err := ndef.ParseTextRecord(r.Payload)
			if err != nil {
				return answer.Invalid
			}
			enc := gen.NdefTextEncodingUtf8
			if t.UTF16 {
				enc = gen.NdefTextEncodingUtf16
			}
			out[i].Text = gen.NewOptNdefText(gen.NdefText{Text: t.Text, Language: gen.NewOptString(t.Language), Encoding: gen.NewOptNdefTextEncoding(enc)})
		case ndef.URIRecordType:
			u, err := ndef.ParseURIRecord(r.Payload)
			if err != nil {
				return answer.Invalid
			}
			out[i].URI = gen.NewOptString(u)
		}
	}
	return answer.NDEFContent(out)
}
