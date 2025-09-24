package lib

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/minio/minio-go/v7"
)

func GetMachineID() (string, error) {
	machineIDBytes, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", err
	}
	machineID := strings.TrimSpace(string(machineIDBytes))
	return machineID, nil
}

func GetBucketName() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}
	machineID, err := MachineID()
	if err != nil {
		return "", err
	}

	// make MinIO and DNS friendly
	hostname = strings.ToLower(strings.ReplaceAll(hostname, ".", "-"))
	machineID = machineID[len(machineID)-8:]
	bucketName := fmt.Sprintf("restic-%s-%s", hostname, machineID)

	// MinIO/S3 bucket naming rules: max 63 chars
	if len(bucketName) > 63 {
		bucketName = bucketName[:63]
	}

	return strings.TrimSpace(bucketName), nil
}

func CreateBucketIfNotExist(ctx context.Context, client *minio.Client) (string, error) {
	bucketName, err := GetBucketName()
	if err != nil {
		return "", nil
	}
	bucketExists, err := client.BucketExists(ctx, bucketName)
	if bucketExists {
		return bucketName, nil
	} else {
		// create the bucket
		opts := minio.MakeBucketOptions{
			ForceCreate:   false,
			ObjectLocking: false,
			Region:        "",
		}
		err := client.MakeBucket(ctx, bucketName, opts)
		if err != nil {
			return "", err
		}
		return bucketName, nil
	}
}
