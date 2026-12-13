// Package app is the composition root shared by the two executable entry points.
package app

import (
	"context"
	"fmt"
	"github.com/microships/workit/internal/cli"
	gitadapter "github.com/microships/workit/internal/git"
	"github.com/microships/workit/internal/index"
	"github.com/microships/workit/internal/viewer"
	"github.com/microships/workit/internal/void"
	"github.com/microships/workit/internal/workdir"
	"github.com/microships/workit/internal/workspace"
	"os"
	"os/signal"
	"syscall"
)

var Version = "0.3.0"

func Main() {
	git := gitadapter.Client{}
	service := workspace.Service{Viewer: viewer.Server{}, Store: index.Store{}, Disk: workdir.Disk{Git: git}, Git: git, Void: void.Vault{}}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := cli.New(service, Version).ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "workit:", err)
		os.Exit(1)
	}
}
