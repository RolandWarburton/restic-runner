package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/rolandwarburton/restic-runner/lib"
	"github.com/urfave/cli/v3"
)

func Backup(ctx context.Context, c *cli.Command) error {
	environment, err := lib.ReadEnvironment()
	if err != nil {
		return err
	}
	bucketName, err := lib.GetBucketName()
	if err != nil {
		return err
	}
	awsURL, err := lib.GetRepositoryName(bucketName)
	if err != nil {
		return err
	}
	// "--exclude-file", "/home/roland/.config/restic/exclude",
	args := []string{
		"backup",
		"--exclude-file", "/home/roland/.config/restic/exclude",
	}

	userArgs := c.Args().Slice()
	if len(userArgs) == 0 || len(userArgs) > 1 {
		return fmt.Errorf("wrong number of arguments")
	}
	lastArg := userArgs[0]
	_, err = os.Stat(lastArg)
	if err != nil {
		return fmt.Errorf("path does not exist: %w", err)
	}
	args = append(args, lastArg)
	args = append(args, c.Args().Slice()...)
	cmd := exec.Command("restic", args...)
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", environment.AWS_ACCESS_KEY_ID))
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", environment.AWS_SECRET_ACCESS_KEY))
	cmd.Env = append(cmd.Env, fmt.Sprintf("RESTIC_PASSWORD=%s", environment.RESTIC_SECRET))
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_ENDPOINT=%s", environment.AWS_ENDPOINT))
	cmd.Env = append(cmd.Env, fmt.Sprintf("RESTIC_REPOSITORY=%s", awsURL))
	cmd.Stdout = os.Stdout
	cmd.Stdout = os.Stderr
	err = cmd.Run()
	if err != nil {
		return err
	}
	return nil
}
