package cmd

import (
	"context"
	"os"

	actions "github.com/rolandwarburton/restic-runner/cmd/actions"
	"github.com/rolandwarburton/restic-runner/internal/ui"
	"github.com/urfave/cli/v3"
)

func Cmd() {
	cmd := &cli.Command{
		Commands: []*cli.Command{
			{
				Name:   "checkhealth",
				Usage:  "create a new S3 bucket and repository",
				Action: actions.Checkhealth,
			},
			{
				Name:   "env",
				Usage:  "print environment to stdout",
				Action: actions.Env,
			},
			{
				Name:   "init",
				Usage:  "create a new S3 bucket and repository",
				Action: actions.Init,
			},
			{
				Name:  "repo",
				Usage: "get information about the repository",
				Commands: []*cli.Command{
					{
						Name:   "backup",
						Usage:  "takes a snapshot",
						Action: actions.Backup,
					},
					{
						Name:   "update-password",
						Usage:  "writes a new password to credstore",
						Action: actions.UpdateRepositoryPassword,
					},
					{
						Name:   "name",
						Usage:  "returns the repository URL",
						Action: actions.RepoName,
					},
					{
						Name:   "snapshots",
						Usage:  "returns the number of snapshots",
						Action: actions.RepoSnapshots,
					},
				},
			},
			{
				Name:  "bucket",
				Usage: "get information about the bucket",
				Commands: []*cli.Command{
					{
						Name:   "name",
						Usage:  "returns the bucket name",
						Action: actions.BucketName,
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		ui.BannerRed(err)
	}
}
