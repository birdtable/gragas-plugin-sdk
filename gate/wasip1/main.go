// Command wasip1 is a plugin that takes in the four packages a plugin is written with: plugin, declarative, wire
// and scratch. The gate builds it for wasip1 (task wasip1), so that a package or a dependency with no wasip1 build
// is red here and not in a plugin. Nothing runs it.
package main

import (
	"os"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/scratch"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

func main() {
	p, err := declarative.New([]byte(scratch.Text(string(wire.AspectValue), "")))
	if err != nil {
		os.Exit(1)
	}
	plugin.Serve(p)
}
