package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{"gs1syntax": gs1syntax}
}

func Pack(table, dir string) ([]byte, error) {
	r, ok := Recipes()[table]
	if !ok {
		return nil, fmt.Errorf("no recipe for %s", table)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	j, err := root.ReadFile("sources.json")
	if err != nil {
		return nil, err
	}
	var recorded []datapack.Source
	if err := json.Unmarshal(j, &recorded); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(dir, "sources.json"), err)
	}
	meta, rows, err := r.Build(root, recorded)
	if err != nil {
		return nil, err
	}
	meta.Name, meta.Snapshot = table, r.Snapshot
	return datapack.Build(meta, rows)
}
