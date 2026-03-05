package cmd

import (
	"context"
	"fmt"
	"os"

	ui "github.com/rolandwarburton/restic-runner/internal/ui"
	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func Checkhealth(ctx context.Context, c *cli.Command) error {
	// check environment
	_, err := lib.ReadEnvironment()
	if err != nil {
		return err
	} else {
		ui.BannerGreen("AWS_ENDPOINT is defined")
		ui.BannerGreen("AWS_ACCESS_KEY_ID is defined")
		ui.BannerGreen("AWS_SECRET_ACCESS_KEY is defined")
		ui.BannerGreen("RESTIC_SECRET is defined")
	}

	// check machine ID
	_, err = os.Stat("/etc/machine-id")
	if err != nil {
		return fmt.Errorf("error reading machine id: %s", err)
	} else {
		ui.BannerGreen("Machine ID is defined")
	}

	// check S3/garage server
	environment, err := lib.ReadEnvironment()
	if err != nil {
		return fmt.Errorf("failed to read environment: %w", err)
	}
	_, err = lib.ListBuckets(ctx)
	if err != nil {
		return fmt.Errorf("failed to contact server: %w", err)
	} else {
		ui.BannerGreen(fmt.Sprintf("Established connection to endpoint: %s", environment.AWS_ENDPOINT))
	}

	// check bucket exists
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return fmt.Errorf("failed to get bucket name: %w", err)
	}
	bucketExists, err := lib.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("repository bucket %s not exist: %w", bucketName, err)
	} else if bucketExists {
		ui.BannerGreen(fmt.Sprintf("Bucket exists: %s", bucketName))
	}

	resticRepositoryExists, snapshotsCount, err := lib.CheckRepositoryExists(bucketName)
	if resticRepositoryExists == false || err != nil {
		return fmt.Errorf("%w", err)
	}
	ui.BannerGreen(fmt.Sprintf("Repository exists (%d snapshots)", snapshotsCount))

	return nil
}
