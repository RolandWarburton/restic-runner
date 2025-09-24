package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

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

func UpdateRepositoryPassword(ctx context.Context, c *cli.Command) error {
	// get args
	args := c.Args()
	if args.Len() == 0 {
		return fmt.Errorf("No argument passed")
	}
	newPassword := args.First()

	// check new password is valid
	isValid := utf8.Valid([]byte(newPassword))
	if !isValid {
		return fmt.Errorf("new password is not valid utf8")
	}

	// check user running script is root (will need to run systemd-creds)
	err := lib.CheckUserIsRoot()
	if err != nil {
		return err
	}

	creds := lib.NewSystemdCreds()
	restic_secret_string, err := creds.DecryptCredential("restic_secret")
	if err != nil {
		return err
	}

	var restic_secret_config lib.Config
	if err := json.Unmarshal([]byte(restic_secret_string), &restic_secret_config); err != nil {
		panic(err)
	}

	restic_secret_config.RESTIC_SECRET = newPassword
	restic_secret_config_bytes, err := json.Marshal(restic_secret_config)
	if err != nil {
		return err
	}
	err = creds.EncryptCredential("restic_secret", string(restic_secret_config_bytes))
	if err != nil {
		return err
	}

	fmt.Println("Successfully updated repository secret in the credstore")
	fmt.Println("Please make sure to update the restic repository password manually if required")

	return nil
}
