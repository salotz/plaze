// Command plz is the plaze play launcher.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/salotz/plaze/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err := cli.Execute(ctx, cli.DefaultIO(), os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "plz: %v\n", err)
		os.Exit(1)
	}
}
