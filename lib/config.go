package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"strings"
	"sync"
)

type Config struct {
	RESTIC_SECRET         string `json:"RESTIC_SECRET"`
	AWS_ENDPOINT          string `json:"AWS_ENDPOINT"`
	AWS_ACCESS_KEY_ID     string `json:"AWS_ACCESS_KEY_ID"`
	AWS_SECRET_ACCESS_KEY string `json:"AWS_SECRET_ACCESS_KEY"`
}

var cachedConfig *Config
var cacheOnce sync.Once
var cacheErr error

func ReadEnvironment() (*Config, error) {
	cacheOnce.Do(func() {
		// TODO quiet flag this
		// fmt.Println("reading from credstore")
		creds := NewSystemdCreds()
		restic_config_string, err := creds.DecryptCredential("restic_secret")
		environment := &Config{}
		if err != nil {
			cacheErr = err
			return
		}

		if err := json.Unmarshal([]byte(restic_config_string), &environment); err != nil {
			cacheErr = err
			return
		}

		cachedConfig = environment
	})
	return cachedConfig, cacheErr
}

func MachineID() (string, error) {
	machineID, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(machineID)), nil
}

func CheckUserIsRoot() error {
	currentUser, err := user.Current()
	if err != nil {
		return fmt.Errorf("failed to get current user: %w", err)
	}

	if currentUser.Uid != "0" || currentUser.Gid != "0" {
		return fmt.Errorf(
			"this command must be run as root, but found UID=%s GID=%s",
			currentUser.Uid,
			currentUser.Gid,
		)
	}
	return nil
}
