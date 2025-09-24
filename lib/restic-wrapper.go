package lib

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func GetRepositoryName(bucketName string) (string, error) {
	environment, err := ReadEnvironment()
	if err != nil {
		return "", err
	}
	awsURL := fmt.Sprintf("s3:%s/%s", environment.AWS_ENDPOINT, bucketName)
	return strings.TrimSpace(awsURL), nil
}

func CheckRepositoryExists(bucketName string) (bool, int, error) {
	environment, err := ReadEnvironment()
	if err != nil {
		return false, 0, err
	}
	awsURL, err := GetRepositoryName(bucketName)
	if err != nil {
		return false, 0, err
	}

	cmd := exec.Command("restic", "snapshots", "--json")
	cmd.Env = append(cmd.Env, fmt.Sprintf("RESTIC_REPOSITORY=%s", awsURL))
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", environment.AWS_ACCESS_KEY_ID))
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", environment.AWS_SECRET_ACCESS_KEY))
	cmd.Env = append(cmd.Env, fmt.Sprintf("RESTIC_PASSWORD=%s", environment.RESTIC_SECRET))
	out, err := cmd.Output()

	// 10 = does not exist
	if cmd.ProcessState.ExitCode() == 10 {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}

	// create a map of snapshots
	var snapshots []map[string]any
	if err := json.Unmarshal(out, &snapshots); err != nil {
		log.Fatalf("failed to parse JSON: %v", err)
	}

	return true, len(snapshots), nil
}

func InitRepository(bucketName string) (string, error) {
	environment, err := ReadEnvironment()
	if err != nil {
		return "", err
	}
	awsURL, err := GetRepositoryName(bucketName)
	if err != nil {
		return "", err
	}

	cmd := exec.Command("restic", "-r", awsURL, "init")
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", environment.AWS_ACCESS_KEY_ID))
	cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", environment.AWS_SECRET_ACCESS_KEY))
	cmd.Env = append(cmd.Env, fmt.Sprintf("RESTIC_PASSWORD=%s", environment.RESTIC_SECRET))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		log.Fatalln(err)
	}
	return "done", nil
}
