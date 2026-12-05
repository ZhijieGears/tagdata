package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/tagdata"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "tagdata", Version: version, Manifest: tagdata.Manifest, Open: tagdata.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
