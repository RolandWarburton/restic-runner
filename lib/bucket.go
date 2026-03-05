package lib

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func GetBucketName() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}
	machineID, err := MachineID()
	if err != nil {
		return "", err
	}

	// make Bucket string DNS friendly
	hostname = strings.ToLower(strings.ReplaceAll(hostname, ".", "-"))
	machineID = machineID[len(machineID)-8:]
	bucketName := fmt.Sprintf("restic-%s-%s", hostname, machineID)

	// bucket naming rules: max 63 chars
	if len(bucketName) > 63 {
		bucketName = bucketName[:63]
	}

	return strings.TrimSpace(bucketName), nil
}

func CreateBucketIfNotExist(ctx context.Context, client *s3.Client) (string, error) {
	bucketName, err := GetBucketName()
	if err != nil {
		return "", err
	}

	_, err = client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucketName)})
	if err == nil {
		fmt.Println("Bucket already exists")
		return bucketName, nil
	}

	_, err = client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucketName)})
	if err != nil {
		return "", err
	}
	return bucketName, nil
}
