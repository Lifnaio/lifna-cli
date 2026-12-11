package main

import (
	"os"

	"github.com/Lifnaio/lifna-cli/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
