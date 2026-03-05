package lib

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func BucketExists(ctx context.Context, bucketName string) (bool, error) {
	client := MakeGarageClient(ctx)
	_, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucketName)})
	if err != nil {
		return false, err
	}
	return true, nil
}

func ListBuckets(ctx context.Context) ([]string, error) {
	client := MakeGarageClient(ctx)
	output, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}
	names := make([]string, len(output.Buckets))
	for i, b := range output.Buckets {
		names[i] = aws.ToString(b.Name)
	}
	return names, nil
}

func MakeGarageClient(ctx context.Context) *s3.Client {
	environment, err := ReadEnvironment()
	if err != nil {
		log.Fatalln(err)
	}

	cfg := aws.Config{
		Region: "garage",
		Credentials: credentials.NewStaticCredentialsProvider(
			environment.AWS_ACCESS_KEY_ID,
			environment.AWS_SECRET_ACCESS_KEY,
			"",
		),
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(environment.AWS_ENDPOINT)
		o.UsePathStyle = true
	})
}
