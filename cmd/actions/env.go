package cmd

import (
	"context"
	"fmt"

	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func Env(ctx context.Context, c *cli.Command) error {
	environment, err := lib.ReadEnvironment()
	if err != nil {
		return err
	}

	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}

	repositoryName, err := lib.GetRepositoryName(bucketName)
	if err != nil {
		return err
	}

	fmt.Println(
		"RESTIC_REPOSITORY=" + repositoryName +
			" AWS_ACCESS_KEY_ID=" + environment.AWS_ACCESS_KEY_ID +
			" AWS_SECRET_ACCESS_KEY=" + environment.AWS_SECRET_ACCESS_KEY +
			" AWS_ENDPOINT=" + environment.AWS_ENDPOINT,
			" RESTIC_PASSWORD=" + environment.RESTIC_SECRET,
	)

	return nil
}
