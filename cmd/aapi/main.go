// Command aapi calls the APIs that I use.
package main

import (
	"os"

	"github.com/andxyz/api-cli/internal/cli"
)

func main() { os.Exit(cli.Execute()) }
