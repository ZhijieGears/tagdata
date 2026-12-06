package answer

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
)

const Invalid = "invalid"

func IfValid(valid bool, s string) string {
	if valid {
		return s
	}
	return Invalid
}

func Value(c map[string]any) string {
	v, _ := c["value"].(string)
	return v
}

func Str(c map[string]any, field string) string {
	v, _ := c[field].(string)
	return v
}

func Valid(c map[string]any) bool { return c["valid"] == true }

func Params(c map[string]any) map[string]any {
	p, _ := c["params"].(map[string]any)
	return p
}

func Int(c map[string]any, param string) int {
	n, ok := Params(c)[param].(json.Number)
	if !ok {
		return 0
	}
	i, err := n.Int64()
	if err != nil {
		panic(fmt.Sprintf("param %s: %v", param, err))
	}
	return int(i)
}

// IsURI tells a GS1 Digital Link URI from AI data (GS1 Digital Link URI Syntax 1.6 section 4: http or https).
func IsURI(v string) bool { return strings.HasPrefix(strings.ToLower(v), "http") }

// PlusHeader tells the binary encodings of the coding schemes introduced in TDS 2.x (headers E6 to FD, TDS 2.3
// table 14-1).
func PlusHeader(v string) bool {
	h := strings.ToUpper(v[:min(2, len(v))])
	return h >= "E6" && h <= "FD"
}

// Bracketed writes AI and value pairs as bracketed AI data, a "(" in a value escaped as the GS1 Barcode Syntax
// Engine 1.4.1 writes it (gs1encoders.h gs1_encoder_getAIdataStr).
func Bracketed(pairs [][2]string) string {
	var b strings.Builder
	for _, p := range pairs {
		b.WriteString("(" + p[0] + ")" + strings.ReplaceAll(p[1], "(", `\(`))
	}
	return b.String()
}

func UDI(valid bool, di, lot, serial, expiry, expiryMonth, manufactured, donation string) string {
	return IfValid(valid, strings.Join([]string{di, lot, serial, expiry, expiryMonth, manufactured, donation}, "|"))
}

func NDEFRecords(c map[string]any) []gen.NdefRecord {
	b, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}
	var r gen.NdefResult
	if err := r.UnmarshalJSON(b); err != nil {
		panic(err)
	}
	return r.Records
}

func NDEFFields(recs []gen.NdefRecord) string {
	parts := make([]string, len(recs))
	for i, r := range recs {
		parts[i] = strings.Join([]string{string(r.Tnf), r.Type, r.ID, r.Payload}, "|")
	}
	return strings.Join(parts, ";")
}

func NDEFContent(recs []gen.NdefRecord) string {
	parts := make([]string, len(recs))
	for i, r := range recs {
		switch {
		case r.Text.Set:
			parts[i] = ndefText(r.Text.Value)
		case r.URI.Set:
			parts[i] = "U:" + r.URI.Value
		case r.SmartPoster.Set:
			sp := r.SmartPoster.Value
			s := []string{"Sp:" + sp.URI}
			for _, t := range sp.Titles {
				s = append(s, ndefText(t))
			}
			s = append(s, string(sp.Action.Or("")), strconv.FormatInt(sp.Size.Or(-1), 10), sp.Type.Or(""))
			for _, ic := range sp.Icons {
				s = append(s, ic.Type+"="+ic.Data)
			}
			parts[i] = strings.Join(s, "|")
		}
	}
	return strings.Join(parts, ";")
}

func ndefText(t gen.NdefText) string {
	return "T:" + t.Language.Value + ":" + string(t.Encoding.Value) + ":" + t.Text
}

func WantAI(c map[string]any) string { return IfValid(Valid(c), Str(c, "bracketed")) }

func WantDL(c map[string]any) string {
	return IfValid(Valid(c), Str(c, "bracketed")+" "+Str(c, "digital_link"))
}

func WantKey(c map[string]any) string { return IfValid(Valid(c), Str(c, "normalized")) }

func WantUDI(c map[string]any) string {
	return UDI(Valid(c), Str(c, "di"), Str(c, "lot"), Str(c, "serial"), Str(c, "expiry"), Str(c, "expiry_month"),
		Str(c, "manufactured"), Str(c, "donation"))
}

func WantPureIdentity(c map[string]any) string { return IfValid(Valid(c), Str(c, "pure_identity")) }

func WantDigitalLink(c map[string]any) string { return IfValid(Valid(c), Str(c, "digital_link")) }

func WantNDEFMessage(c map[string]any) string { return IfValid(Valid(c), NDEFFields(NDEFRecords(c))) }

func WantNDEFContent(c map[string]any) string { return IfValid(Valid(c), NDEFContent(NDEFRecords(c))) }
