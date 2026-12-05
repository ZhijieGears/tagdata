package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	_ "github.com/ZhijieGears/tagdata/gen"
)

func values() []string {
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", "parse-gs1.json"))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []struct {
			Value string `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	out := make([]string, len(f.Cases))
	for i, c := range f.Cases {
		out[i] = c.Value
	}
	return out
}

func Run(parse func(string)) {
	vs := values()
	for range 10 {
		for _, v := range vs {
			func() {
				defer func() { _ = recover() }()
				parse(v)
			}()
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(vs)
	runtime.KeepAlive(parse)
}
