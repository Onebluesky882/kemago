package storage

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type R2Service struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
}

func NewR2Service(client *s3.Client, bucket string) *R2Service {
	return &R2Service{
		client:    client,
		presigner: s3.NewPresignClient(client),
		bucket:    bucket,
	}
}

func (r *R2Service) PresignPut(
	ctx context.Context,
	key string,
	contentType string,
) (string, error) {

	result, err := r.presigner.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(r.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", err
	}

	return result.URL, nil
}
