package cmd

import (
	"context"
	"fmt"

	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func RepoName(ctx context.Context, c *cli.Command) error {
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}
	repoName, err := lib.GetRepositoryName(bucketName)
	if err != nil {
		return err
	}
	fmt.Println(repoName)
	return nil
}

func RepoSnapshots(ctx context.Context, c *cli.Command) error {
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}
	_, snapshotsLength, err := lib.CheckRepositoryExists(bucketName)
	if err != nil {
		return err
	}
	fmt.Println(snapshotsLength)
	return nil
}

