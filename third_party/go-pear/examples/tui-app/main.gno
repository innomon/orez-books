package main

import (
	"gno.land/p/pear"
	"gno.land/p/pear/tui"
)

func main() {
	app := tui.New("Pear P2P Node Monitor")
	app.AddText("Runtime: " + pear.RuntimeName())
	app.AddText("Engine: " + pear.Version())
	app.AddProgress("Swarm Synchronization", 0.95)
	println(app.Render())
}
