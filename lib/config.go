package lib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/user"
	"strings"
	"sync"
)

const (
	// where to find the token for openbao
	openbaoTokenFile = "/etc/credentials/openbao-token"
	// where to get additional secrets from openbao
	openbaoBaseURL = "https://secrets.wirecrop.net/v1"
	// shared restic information:
	//   AWS_ENDPOINT
	//   AWS_ACCESS_KEY_ID
	//   AWS_SECRET_ACCESS_KEY
	resticAccessKey = "/kv/data/common/restic"
	// the restic repository password is stored at:
	// /kv/data/{hostname}/restic
)

type Config struct {
	RESTIC_SECRET         string
	AWS_ENDPOINT          string
	AWS_ACCESS_KEY_ID     string
	AWS_SECRET_ACCESS_KEY string
}

var cachedConfig *Config
var cacheOnce sync.Once
var cacheErr error

func ReadEnvironment() (*Config, error) {
	cacheOnce.Do(func() {
		// read the AWS credentials from openbao
		awsVals, err := fetchAWSCredentials()
		if err != nil {
			cacheErr = err
			return
		}
		// read the restic password from openbao
		resticVals, err := fetchResticCredentials()
		if err != nil {
			cacheErr = err
			return
		}
		// construct the config
		cfg := &Config{
			AWS_ACCESS_KEY_ID:     awsVals["AWS_ACCESS_KEY_ID"],
			AWS_SECRET_ACCESS_KEY: awsVals["AWS_SECRET_ACCESS_KEY"],
			AWS_ENDPOINT:          awsVals["AWS_ENDPOINT"],
			RESTIC_SECRET:         resticVals["RESTIC_SECRET"],
		}
		if cfg.AWS_ACCESS_KEY_ID == "" || cfg.AWS_SECRET_ACCESS_KEY == "" ||
			cfg.AWS_ENDPOINT == "" || cfg.RESTIC_SECRET == "" {
			cacheErr = fmt.Errorf("missing required config")
			return
		}
		cachedConfig = cfg
	})
	return cachedConfig, cacheErr
}

// Reads AWS credentials from OpenBao
// Returns:
//
//	AWS_ENDPOINT
//	AWS_ACCESS_KEY_ID
//	AWS_SECRET_ACCESS_KEY
func fetchAWSCredentials() (map[string]string, error) {
	url := openbaoBaseURL + resticAccessKey
	tokenBytes, err := os.ReadFile(openbaoTokenFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read openbao token from %s: %w", openbaoTokenFile, err)
	}
	token := strings.TrimSpace(string(tokenBytes))

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create openbao request: %w", err)
	}
	req.Header.Set("X-Vault-Token", token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach openbao at %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openbao returned status %d for %s", resp.StatusCode, url)
	}

	var result struct {
		Data struct {
			Data map[string]string `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse openbao response: %w", err)
	}

	vals := result.Data.Data
	for _, key := range []string{
		"AWS_ENDPOINT",
		"AWS_ACCESS_KEY_ID",
		"AWS_SECRET_ACCESS_KEY",
	} {
		if vals[key] == "" {
			return nil, fmt.Errorf("openbao response missing required key: %s", key)
		}
	}

	return vals, nil
}

// Reads restic password from OpenBao at /kv/data/{hostname}/restic
// Returns: RESTIC_SECRET
func fetchResticCredentials() (map[string]string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("failed to get hostname: %w", err)
	}

	tokenBytes, err := os.ReadFile(openbaoTokenFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read openbao token from %s: %w", openbaoTokenFile, err)
	}
	token := strings.TrimSpace(string(tokenBytes))

	url := fmt.Sprintf("%s/kv/data/%s/restic", openbaoBaseURL, hostname)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create openbao request: %w", err)
	}
	req.Header.Set("X-Vault-Token", token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach openbao at %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openbao returned status %d for %s", resp.StatusCode, url)
	}

	var result struct {
		Data struct {
			Data map[string]string `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse openbao response: %w", err)
	}

	vals := result.Data.Data
	if vals["RESTIC_SECRET"] == "" {
		return nil, fmt.Errorf("openbao response missing required key: RESTIC_SECRET")
	}

	return vals, nil
}

// determines the restic repository password based on the machine ID
// and saves it to openbao under /kv/{hostname}/restic
func SaveResticPasswordToOpenBao() error {
	machineID, err := MachineID()
	if err != nil {
		return fmt.Errorf("failed to read machine-id: %w", err)
	}

	hostname, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("failed to get hostname: %w", err)
	}

	tokenBytes, err := os.ReadFile(openbaoTokenFile)
	if err != nil {
		return fmt.Errorf("failed to read openbao token: %w", err)
	}
	token := strings.TrimSpace(string(tokenBytes))

	// check if the secret already exists in OpenBao
	checkURL := fmt.Sprintf("%s/kv/data/%s/restic", openbaoBaseURL, hostname)
	checkReq, err := http.NewRequest(http.MethodGet, checkURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create check request: %w", err)
	}
	checkReq.Header.Set("X-Vault-Token", token)
	checkResp, err := http.DefaultClient.Do(checkReq)
	if err != nil {
		return fmt.Errorf("failed to reach openbao: %w", err)
	}
	checkResp.Body.Close()
	if checkResp.StatusCode == http.StatusOK {
		return nil
	}

	body, err := json.Marshal(map[string]any{
		"data": map[string]string{
			"RESTIC_SECRET": machineID,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	url := fmt.Sprintf("%s/kv/data/%s/restic", openbaoBaseURL, hostname)
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("X-Vault-Token", token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach openbao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("openbao returned status %d", resp.StatusCode)
	}

	return nil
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
