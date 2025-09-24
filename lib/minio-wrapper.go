package lib

import (
	"context"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Environment struct {
	AwsAccessKeyID     string
	AwsSecretAccessKey string
	AwsEndpoint        string
	ResticSecret       string
	MachineID          string
}

func MakeClient(ctx context.Context) (client *minio.Client) {
	environment, err := ReadEnvironment()
	if err != nil {
		log.Fatalln(err)
	}

	useSSL := true

	// Initialize minio client object.
	minioClient, err := minio.New(environment.AWS_ENDPOINT, &minio.Options{
		Creds:  credentials.NewStaticV4(environment.AWS_ACCESS_KEY_ID, environment.AWS_SECRET_ACCESS_KEY, ""),
		Secure: useSSL,
		Region: "",
	})
	if err != nil {
		log.Fatalln(err)
	}

	return minioClient
}
