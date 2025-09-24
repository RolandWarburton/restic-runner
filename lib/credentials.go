package lib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SystemdCreds provides methods for managing systemd credentials
type SystemdCreds struct {
	CredStoreDir string
}

// NewSystemdCreds creates a new SystemdCreds instance with default settings
func NewSystemdCreds() *SystemdCreds {
	return &SystemdCreds{
		CredStoreDir: "/etc/credstore",
	}
}

func isRunningInSystemd() bool {
	INVOCATION_ID := os.Getenv("INVOCATION_ID")
	if INVOCATION_ID == "" {
		return false
	}
	return true
}

// TODO prevent running this in systemd service files
// EncryptCredential encrypts a credential and stores it in the credential store
func (sc *SystemdCreds) EncryptCredential(name, password string) error {
	credPath := filepath.Join(sc.CredStoreDir, name+".cred")

	// Ensure the credstore directory exists
	if err := sc.ensureCredStoreDir(); err != nil {
		return fmt.Errorf("failed to create credstore directory: %w", err)
	}

	// Build the command
	var cmd *exec.Cmd
	args := []string{"sudo", "systemd-creds", "encrypt", "--tpm2-device=auto"}
	args = append(args, "-", credPath)

	cmd = exec.Command(args[0], args[1:]...)

	// Set up stdin to provide the password
	cmd.Stdin = strings.NewReader(password)

	// Capture output
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to encrypt credential: %w, output: %s", err, string(output))
	}

	return nil
}

// DecryptCredential decrypts a credential from the credential store
func (sc *SystemdCreds) DecryptCredential(name string) (string, error) {

	var output []byte
	var err error
	isSystemd := isRunningInSystemd()
	if isSystemd {
		// inside systemd so we can read credentials like so
		credPath := os.Getenv("CREDENTIALS_DIRECTORY") + "/restic_secret.cred"
		output, err = os.ReadFile(credPath)
		if err != nil {
			return "", fmt.Errorf("failed to read credential file: %w", err)
		}
	} else {
		// outside of systemd so we need to decrypt the credentials first
		credPath := filepath.Join(sc.CredStoreDir, name+".cred")
		if _, err := os.Stat(credPath); os.IsNotExist(err) {
			return "", fmt.Errorf("credential file does not exist: %s", credPath)
		}
		var cmd *exec.Cmd
		args := []string{"sudo", "systemd-creds", "decrypt", credPath}
		cmd = exec.Command(args[0], args[1:]...)
		output, err = cmd.Output()
		if err != nil {
			return "", fmt.Errorf("failed to decrypt credential: %w", err)
		}
	}

	return strings.TrimSpace(string(output)), nil
}

// ListCredentials lists all credential files in the credential store
func (sc *SystemdCreds) ListCredentials() ([]string, error) {
	files, err := filepath.Glob(filepath.Join(sc.CredStoreDir, "*.cred"))
	if err != nil {
		return nil, fmt.Errorf("failed to list credential files: %w", err)
	}

	var credentials []string
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".cred")
		credentials = append(credentials, name)
	}

	return credentials, nil
}

// TODO prevent running this in systemd service files
// ensureCredStoreDir creates the credential store directory if it doesn't exist
func (sc *SystemdCreds) ensureCredStoreDir() error {
	var cmd *exec.Cmd
	args := []string{"sudo", "mkdir", "-p", sc.CredStoreDir}

	cmd = exec.Command(args[0], args[1:]...)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

// CredentialExists checks if a credential file exists
func (sc *SystemdCreds) CredentialExists(name string) bool {
	credPath := filepath.Join(sc.CredStoreDir, name+".cred")
	_, err := os.Stat(credPath)
	return !os.IsNotExist(err)
}
