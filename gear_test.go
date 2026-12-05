package tagdata

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/tagdata/data"
)

var dataDir string

var packages = []string{"gs1syntax"}

func TestMain(m *testing.M) {
	os.Exit(func() int {
		cache, err := os.MkdirTemp("", "tagdata-cache")
		if err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(cache) }()
		if err := os.Setenv("XDG_CACHE_HOME", cache); err != nil {
			panic(err)
		}
		if dataDir, err = os.MkdirTemp("", "tagdata-data"); err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(dataDir) }()
		for _, name := range packages {
			args := []string{"build", name, filepath.Join("data", name, "sources"), dataDir}
			if err := build.Run(Manifest, data.Recipes(), args, io.Discard); err != nil {
				panic(err)
			}
		}
		return m.Run()
	}())
}

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serverWith(t, dataDir, gearkit.LoadModes()["eager"])
}

// loadModes runs a test with the units loaded at start-up and on first use (launchpad docs/platform/performance.md
// section 2).
func loadModes(t *testing.T, test func(t *testing.T, c gearkit.Config)) {
	for name, c := range gearkit.LoadModes() {
		t.Run(name, func(t *testing.T) { test(t, c) })
	}
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	g, _, err := New(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) }
	h, err := Handler(g)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "tagdata", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

func params(c map[string]any) map[string]any {
	p := map[string]any{}
	if m, ok := c["params"].(map[string]any); ok {
		for k, v := range m {
			p[k] = v
		}
	}
	return p
}

func results(c map[string]any) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" {
			r[k] = v
		}
	}
	return r
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: tagdata\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestCasesOverHTTP(t *testing.T) {
	loadModes(t, func(t *testing.T, c gearkit.Config) { casesOverHTTP(t, serverWith(t, dataDir, c)) })
}

func casesOverHTTP(t *testing.T, s *httptest.Server) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f struct {
			Operation string           `json:"operation"`
			Cases     []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		batches := map[string][]map[string]any{}
		var order []string
		for _, c := range f.Cases {
			key, _ := json.Marshal(params(c))
			if _, ok := batches[string(key)]; !ok {
				order = append(order, string(key))
			}
			batches[string(key)] = append(batches[string(key)], c)
		}
		for _, key := range order {
			cases := batches[key]
			req := params(cases[0])
			values := []any{}
			for _, c := range cases {
				values = append(values, c["value"])
			}
			req["values"] = values
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for i, c := range cases {
				if want := results(c); !reflect.DeepEqual(got.Results[i], want) {
					t.Errorf("%s %q:\n got  %v\n want %v", f.Operation, c["value"], got.Results[i], want)
				}
			}
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	cases := []struct {
		name, path string
		body       any
	}{
		{"no values", "/gs1/parse", map[string]any{}},
		{"empty batch", "/gs1/parse", map[string]any{"values": []string{}}},
		{"too many", "/gs1/parse", map[string]any{"values": make([]string, 1001)}},
		{"too long", "/gs1/parse", map[string]any{"values": []string{strings.Repeat("1", 4097)}}},
		{"stem without scheme", "/gs1/parse", map[string]any{"values": []string{"x"}, "digital_link_stem": "id.gs1.org"}},
		{"stem with query", "/gs1/parse", map[string]any{"values": []string{"x"}, "digital_link_stem": "https://a/?b"}},
		{"not json", "/gs1/parse", "{"},
		{"udi without values", "/udi/parse", map[string]any{}},
		{"udi too long", "/udi/parse", map[string]any{"values": []string{strings.Repeat("+", 4097)}}},
		{"no key", "/gs1/key/check", map[string]any{"values": []string{"x"}}},
		{"unknown key", "/gs1/key/check", map[string]any{"key": "isbn", "values": []string{"x"}}},
		{"key too long", "/gs1/key/check", map[string]any{"key": "gtin", "values": []string{strings.Repeat("1", 65)}}},
		{"epc too long", "/epc/parse", map[string]any{"values": []string{strings.Repeat("3", 1025)}}},
		{"unknown coding", "/epc/encode", map[string]any{"values": []string{"x"}, "coding": "sgtin-64"}},
		{"filter too large", "/epc/encode", map[string]any{"values": []string{"x"}, "filter": 64}},
		{"company prefix too short", "/epc/encode", map[string]any{"values": []string{"x"}, "company_prefix_length": 5}},
		{"ndef too long", "/ndef/parse", map[string]any{"values": []string{strings.Repeat("D", 16385)}}},
		{"unknown container", "/ndef/parse", map[string]any{"values": []string{"D00000"}, "container": "t3t"}},
		{"message without records", "/ndef/encode", map[string]any{"values": []any{map[string]any{"records": []any{}}}}},
		{"unknown tnf", "/ndef/encode", map[string]any{"values": []any{map[string]any{"records": []any{map[string]any{"tnf": "reserved"}}}}}},
		{"language too long", "/ndef/encode", map[string]any{"values": []any{map[string]any{"records": []any{map[string]any{"text": map[string]any{"text": "a", "language": strings.Repeat("a", 64)}}}}}}},
		{"unknown action", "/ndef/encode", map[string]any{"values": []any{map[string]any{"records": []any{map[string]any{"smart_poster": map[string]any{"uri": "https://a", "action": "run"}}}}}}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{"values": []string{"x"}})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestOperationsWithoutTheirDataPackage(t *testing.T) {
	loadModes(t, func(t *testing.T, c gearkit.Config) { withoutTheirDataPackage(t, serverWith(t, t.TempDir(), c)) })
}

func withoutTheirDataPackage(t *testing.T, s *httptest.Server) {
	for path, req := range map[string]any{
		"/gs1/parse":     map[string]any{"values": []string{"(01)09520123456788"}},
		"/gs1/key/check": map[string]any{"key": "gtin", "values": []string{"09520123456788"}},
		"/udi/parse":     map[string]any{"values": []string{"+A123BJC5D6E71G"}},
		"/epc/parse":     map[string]any{"values": []string{"3066C4409047E140075BCD15"}},
		"/epc/encode":    map[string]any{"values": []string{"urn:epc:id:gid:952056.2718.1414"}},
	} {
		code, _, body := post(t, s.URL+path, req)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
			t.Errorf("%s without its data package: %d %s", path, code, body)
		}
	}
	for path, req := range map[string]any{
		"/ndef/parse":  map[string]any{"values": []string{"D00000"}},
		"/ndef/encode": map[string]any{"values": []any{map[string]any{"records": []any{map[string]any{"tnf": "empty"}}}}},
	} {
		if code, _, body := post(t, s.URL+path, req); code != http.StatusOK {
			t.Errorf("%s needs no data package: %d %s", path, code, body)
		}
	}
}

func TestManifestListsTheBuiltPackages(t *testing.T) {
	for _, name := range packages {
		if err := build.Run(Manifest, data.Recipes(), []string{"release", name, filepath.Join(dataDir, name+".gpk")}, io.Discard); err != nil {
			t.Error(err)
		}
	}
}
