// Command pipeline-sketchbook shows the experiments behind a mission as a local website.
package main

import (
	"os"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
