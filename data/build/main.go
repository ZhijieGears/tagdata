package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/tagdata"
	"github.com/ZhijieGears/tagdata/data"
)

func main() { build.Main(tagdata.Manifest, data.Recipes()) }
