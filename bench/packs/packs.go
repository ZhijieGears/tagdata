package packs

import (
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/tagdata/data"
	"github.com/ZhijieGears/tagdata/ops"
)

func open(table, sources string) *datapack.Pack {
	b, err := data.Pack(table, sources)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "packs")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, table+".gpk"), b, 0o600); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, table+".gpk")
	if err != nil {
		panic(err)
	}
	_ = os.RemoveAll(dir)
	return p
}

func GS1(root string) *ops.GS1Dictionary {
	d, err := data.GS1Of(open("gs1syntax", filepath.Join(root, "data", "gs1syntax", "sources")))
	if err != nil {
		panic(err)
	}
	return d
}
