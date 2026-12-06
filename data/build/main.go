// Command build fetches, builds, lists and releases the Gear's data packages and raw files (gearkit
// datapack/build): go run ./data/build from the repository root.
package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/tagdata"
	"github.com/ZhijieGears/tagdata/data"
)

func main() { build.Main(tagdata.Manifest, data.Recipes()) }
