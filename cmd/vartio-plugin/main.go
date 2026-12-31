package main

import (
	"log"

	"github.com/cooodyli/vartio-plugin-bitbrowser/bitbrowser"
	"github.com/cooodyli/vartio/sdk"
)

func main() {
	if err := sdk.Serve(bitbrowser.New()); err != nil {
		log.Fatal(err)
	}
}
