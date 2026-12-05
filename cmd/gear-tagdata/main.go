package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/tagdata"
)

var version = "dev"

func main() {
	h, err := tagdata.Handler(tagdata.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "tagdata", Version: version, Manifest: tagdata.Manifest, Handler: h,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
