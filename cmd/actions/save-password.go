package cmd

import (
	"context"
	"fmt"

	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func SavePassword(ctx context.Context, c *cli.Command) error {
	if err := lib.SaveResticPasswordToOpenBao(); err != nil {
		return err
	}
	fmt.Println("Restic password saved to OpenBao")
	return nil
}
