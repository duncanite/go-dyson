// dyson reads and drives a Dyson Pure Cool Link purifier on the LAN; the
// command is internal/cli.
package main

import (
	"context"
	"os"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-dyson/internal/cli"
)

func main() {
	// The process's transport is what the account's client goes through.
	// The strictest Dyson's servers take: a hybrid key exchange, and the
	// keys a public authority issues.
	posture := xhttp.Config{TLS: xhttp.AnyHybrid, Certificates: xhttp.AnyKeys}

	app.Main(&app.Options{Name: "dyson", HTTP: posture}, func(ctx context.Context) error {
		env := cli.Environment{Args: os.Args[1:], In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv}

		if code := cli.Run(ctx, env); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}
