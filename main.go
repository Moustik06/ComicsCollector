package main

import (
	"github.com/Moustik06/ComicsCollector/cmd"
)

var (
	app = cmd.GetApp()
)

func main() {

	app.Run()
}
