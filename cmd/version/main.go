package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v2"

	composer "github.com/aquasecurity/go-composer-version/pkg"
)

func main() {
	app := &cli.App{
		Commands: []*cli.Command{
			{
				Name:    "compare",
				Aliases: []string{"c"},
				Usage:   "compare two versions",
				Action: func(c *cli.Context) error {
					s1 := c.Args().Get(0)
					v1, err := composer.NewVersion(s1)
					if err != nil {
						log.Fatalf("failed to parse composer version (%s): %s", s1, err)
					}

					s2 := c.Args().Get(1)
					v2, err := composer.NewVersion(s2)
					if err != nil {
						log.Fatalf("failed to parse composer version (%s): %s", s2, err)
					}

					fmt.Println(v1.Compare(v2))
					return nil
				},
			},
			{
				Name:    "satisfy",
				Aliases: []string{"s"},
				Usage:   "check if the version satisfies the constraint",
				Action: func(ctx *cli.Context) error {
					s1 := ctx.Args().Get(0)
					v, err := composer.NewVersion(s1)
					if err != nil {
						log.Fatalf("failed to parse composer version (%s): %s", s1, err)
					}

					s2 := ctx.Args().Get(1)
					c, err := composer.NewConstraints(s2)
					if err != nil {
						log.Fatalf("failed to parse composer constraint (%s): %s", s2, err)
					}

					fmt.Println(c.Check(v))
					return nil
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
