package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"

	"github.com/Dopesonic/worker-service/cmd"
	msentry "github.com/Dopesonic/worker-service/internal/app/monitor/sentry"
	"github.com/Dopesonic/worker-service/internal/pkg/constant"
)

func main() {
	app := &cli.App{
		Name:    constant.AppName,
		Version: constant.Version,
		Usage:   "MoM Boilerplate V2 — шаблон Go сервиса",
		Commands: []*cli.Command{
			cmd.WebServer(),
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "no-json",
				Usage: "Человеко-читаемый формат логов вместо JSON",
			},
		},
	}

	defer msentry.Flush()

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
