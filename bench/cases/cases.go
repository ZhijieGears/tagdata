package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ZhijieGears/tagdata/gen"
	"github.com/ZhijieGears/tagdata/internal/casejson"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

func plain(c map[string]any) bool { return answer.Params(c) == nil }

// The Text, URI and Smart Poster records (NFC Forum Text RTD 1.0, URI RTD 1.0 and Smart Poster RTD 1.0).
func wellKnownContent(c map[string]any) bool {
	return slices.ContainsFunc(answer.NDEFRecords(c), func(r gen.NdefRecord) bool {
		return r.Tnf == gen.NdefTnfWellKnown && (r.Type == "T" || r.Type == "U" || r.Type == "Sp")
	})
}

var Sources = map[string]Source{
	"AI 元素串": {File: "parse-gs1.json", Select: func(c map[string]any) bool {
		return plain(c) && !answer.IsURI(answer.Value(c))
	}},
	"GS1 数字链接 URI": {File: "parse-gs1.json", Select: func(c map[string]any) bool {
		return plain(c) && answer.IsURI(answer.Value(c))
	}},
	"GS1 标识代码": {File: "check-gs1-key.json"},
	"UDI":      {File: "parse-udi.json"},
	"EPC 二进制": {File: "parse-epc.json", Select: func(c map[string]any) bool {
		v := answer.Value(c)
		return v != "" && !strings.HasPrefix(v, "urn:") && !answer.PlusHeader(v)
	}},
	"EPC 二进制（TDS 2.x 的“+”与“++”方案）": {File: "parse-epc.json", Select: func(c map[string]any) bool {
		return len(answer.Params(c)) == 0 && answer.PlusHeader(answer.Value(c))
	}},
	"EPC 与 GS1 数据": {File: "encode-epc.json", Select: func(c map[string]any) bool {
		v := answer.Value(c)
		return v != "" && !strings.HasPrefix(v, "urn:") && answer.Params(c)["coding"] == nil
	}},
	"NDEF 消息":   {File: "parse-ndef.json", Select: plain},
	"NDEF 记录类型": {File: "parse-ndef.json", Select: func(c map[string]any) bool { return plain(c) && wellKnownContent(c) }},
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}
