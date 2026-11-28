package main

import (
	"gno.land/p/pear"
)

func main() {
	println("🍐 Welcome to Pear App running on GnoVM!")
	println("Runtime:", pear.RuntimeName())
	println("Engine Version:", pear.Version())
}
