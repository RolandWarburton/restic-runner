package cmd

import (
	"context"
	"fmt"

	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func BucketName(ctx context.Context, c *cli.Command) error {
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}
	fmt.Println(bucketName)
	return nil
}
