package cmd

import (
	"context"
	"fmt"

	"github.com/rolandwarburton/restic-runner/internal/ui"
	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func Init(ctx context.Context, cmd *cli.Command) error {
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}
	ui.BannerGray(fmt.Sprintf("OPERATING ON BUCKET: %s", bucketName))

	minioClient := lib.MakeClient(ctx)
	_, err = lib.CreateBucketIfNotExist(ctx, minioClient)
	if err != nil {
		return err
	}

	// check if repo exists & create it
	fmt.Println("checking if repository exists")
	repoExists, snapshotsLength, err := lib.CheckRepositoryExists(bucketName)
	if err != nil {
		fmt.Println("failed to check if repository exists: %w", err)
	}

	if repoExists {
		println(fmt.Sprintf("found repository with %d snapshots", snapshotsLength))
	} else {
		ui.BannerGray(fmt.Sprintf("Creating new S3 bucket %s", bucketName))
		lib.InitRepository(bucketName)
	}

	return nil
}
