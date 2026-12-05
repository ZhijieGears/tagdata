package ops

import (
	"encoding/binary"
	"encoding/hex"
	"strings"
	"unicode/utf16"

	"github.com/ZhijieGears/tagdata/gen"
)

func EncodeNDEF(m gen.NdefMessageInput) gen.NdefEncodeResult {
	r := gen.NdefEncodeResult{Value: m, Problems: []gen.ValueProblem{}, Records: []gen.NdefRecord{}}
	recs := make([]ndefOut, len(m.Records))
	for i, in := range m.Records {
		rec, p := ndefRecordOf(in)
		if p != "" {
			setNDEFProblem(&r.Valid, &r.Problems, &r.Record, ndefProblem{p, i})
			return r
		}
		recs[i] = rec
	}
	b, p := writeNDEF(recs)
	if p.problem != "" {
		setNDEFProblem(&r.Valid, &r.Problems, &r.Record, p)
		return r
	}
	r.Message = gen.NewOptString(upperHex(b))
	read, p := readNDEF(b)
	r.Records = ndefRecords(read)
	setNDEFProblem(&r.Valid, &r.Problems, &r.Record, p)
	return r
}

type ndefOut struct {
	tnf     byte
	typ, id string
	payload []byte
}

func tnfOf(t gen.NdefTnf) byte {
	switch t {
	case gen.NdefTnfEmpty:
		return tnfEmpty
	case gen.NdefTnfWellKnown:
		return tnfWellKnown
	case gen.NdefTnfMedia:
		return tnfMedia
	case gen.NdefTnfAbsoluteURI:
		return tnfAbsoluteURI
	case gen.NdefTnfExternal:
		return tnfExternal
	case gen.NdefTnfUnknown:
		return tnfUnknown
	}
	return tnfEmpty
}

func ndefRecordOf(in gen.NdefRecordInput) (ndefOut, gen.ValueProblem) {
	given := 0
	for _, set := range []bool{in.Text.Set, in.URI.Set, in.SmartPoster.Set, in.Tnf.Set} {
		if set {
			given++
		}
	}
	if given != 1 {
		return ndefOut{}, ProblemFormat
	}
	out := ndefOut{tnf: tnfWellKnown, id: in.ID.Value}
	var p gen.ValueProblem
	switch {
	case in.Text.Set:
		out.typ = "T"
		out.payload, p = ndefTextPayload(in.Text.Value)
	case in.URI.Set:
		out.typ, out.payload = "U", ndefURIPayload(in.URI.Value)
	case in.SmartPoster.Set:
		out.typ = "Sp"
		out.payload, p = smartPosterPayload(in.SmartPoster.Value)
	default:
		out.tnf, out.typ = tnfOf(in.Tnf.Value), in.Type.Value
		out.payload, p = hexPayload(in.Payload.Value)
	}
	return out, p
}

func hexPayload(s string) ([]byte, gen.ValueProblem) {
	if len(s)%2 != 0 {
		return nil, ProblemLength
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, ProblemCharset
	}
	return b, ""
}

// writeNDEF writes records without chunks, as short records when the payload has at most 255 bytes (NFC Forum
// NDEF 1.0).
func writeNDEF(recs []ndefOut) ([]byte, ndefProblem) {
	var b []byte
	for i, r := range recs {
		if len(r.typ) > 255 || len(r.id) > 255 {
			return nil, ndefProblem{ProblemLength, i}
		}
		flags := r.tnf
		if i == 0 {
			flags |= ndefMB
		}
		if i == len(recs)-1 {
			flags |= ndefME
		}
		short := len(r.payload) <= 255
		if short {
			flags |= ndefSR
		}
		if r.id != "" {
			flags |= ndefIL
		}
		b = appendBE(append(b, flags), int64(len(r.typ)), 1)
		if short {
			b = appendBE(b, int64(len(r.payload)), 1)
		} else {
			b = appendBE(b, int64(len(r.payload)), 4)
		}
		if r.id != "" {
			b = appendBE(b, int64(len(r.id)), 1)
		}
		b = append(b, r.typ...)
		b = append(b, r.id...)
		b = append(b, r.payload...)
	}
	return b, ndefProblem{}
}

func appendBE(b []byte, v int64, n int) []byte {
	for s := 8 * (n - 1); s >= 0; s -= 8 {
		b = append(b, byte(v>>s&0xFF))
	}
	return b
}

func ndefTextPayload(t gen.NdefText) ([]byte, gen.ValueProblem) {
	lang := t.Language.Or("en")
	if len(lang) > 63 {
		return nil, ProblemLength
	}
	status := byte(len(lang) & 0x3F)
	var body []byte
	if t.Encoding.Or(gen.NdefTextEncodingUtf8) == gen.NdefTextEncodingUtf16 {
		status |= 0x80
		for _, u := range utf16.Encode([]rune(t.Text)) {
			body = binary.BigEndian.AppendUint16(body, u)
		}
	} else {
		body = []byte(t.Text)
	}
	out := make([]byte, 0, 1+len(lang)+len(body))
	out = append(out, status)
	out = append(out, lang...)
	return append(out, body...), ""
}

// ndefURIPayload abbreviates the URI with the longest identifier code it starts with, as ndeflib 0.3.3 does.
func ndefURIPayload(u string) []byte {
	code := 0
	for i, p := range uriPrefixes {
		if p != "" && strings.HasPrefix(u, p) && len(p) > len(uriPrefixes[code]) {
			code = i
		}
	}
	out := make([]byte, 0, 1+len(u)-len(uriPrefixes[code]))
	out = append(out, byte(code))
	return append(out, u[len(uriPrefixes[code]):]...)
}

// smartPosterPayload writes the records of a Smart Poster in the order ndeflib 0.3.3 writes them: URI, titles,
// action, icons, size, type.
func smartPosterPayload(sp gen.NdefSmartPoster) ([]byte, gen.ValueProblem) {
	recs := []ndefOut{{tnf: tnfWellKnown, typ: "U", payload: ndefURIPayload(sp.URI)}}
	for _, t := range sp.Titles {
		p, prob := ndefTextPayload(t)
		if prob != "" {
			return nil, prob
		}
		recs = append(recs, ndefOut{tnf: tnfWellKnown, typ: "T", payload: p})
	}
	if sp.Action.Set {
		for i, a := range posterActions {
			if a == sp.Action.Value {
				recs = append(recs, ndefOut{tnf: tnfWellKnown, typ: "act", payload: []byte{byte(i)}})
			}
		}
	}
	for _, ic := range sp.Icons {
		if !strings.HasPrefix(ic.Type, "image/") && !strings.HasPrefix(ic.Type, "video/") {
			return nil, ProblemRecordType
		}
		data, prob := hexPayload(ic.Data)
		if prob != "" {
			return nil, prob
		}
		recs = append(recs, ndefOut{tnf: tnfMedia, typ: ic.Type, payload: data})
	}
	if sp.Size.Set {
		recs = append(recs, ndefOut{tnf: tnfWellKnown, typ: "s", payload: appendBE(nil, sp.Size.Value, 4)})
	}
	if sp.Type.Set {
		recs = append(recs, ndefOut{tnf: tnfWellKnown, typ: "t", payload: []byte(sp.Type.Value)})
	}
	b, p := writeNDEF(recs)
	return b, p.problem
}
