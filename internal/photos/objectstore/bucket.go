package objectstore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/logging"
)

const bucket = "heyagent-photos"

var errStorage = errors.New("object unavailable")

type Bucket struct{ client *s3.Client }

func New(namespace, key, secret string) (Bucket, error) {
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(namespace) || key == "" || secret == "" {
		return Bucket{}, errStorage
	}
	return connect("https://"+namespace+".compat.objectstorage.ap-osaka-1.oraclecloud.com", key, secret), nil
}

func connect(endpoint, key, secret string) Bucket {
	return Bucket{s3.New(s3.Options{
		Region: "ap-osaka-1", BaseEndpoint: aws.String(endpoint), UsePathStyle: true,
		Credentials:                credentials.NewStaticCredentialsProvider(key, secret, ""),
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		Logger:                     logging.Nop{}, RetryMaxAttempts: 1,
		HTTPClient: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	})}
}

func (b Bucket) Get(ctx context.Context, key string) ([]byte, error) {
	obj, err := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: &key})
	if err != nil {
		return nil, errStorage
	}
	defer func() { _ = obj.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(obj.Body, 4<<20+1))
	if err != nil || len(data) > 4<<20 {
		return nil, errStorage
	}
	return data, nil
}

func (b Bucket) put(ctx context.Context, key string, data []byte) error {
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: &key, Body: bytes.NewReader(data), ContentType: aws.String("image/jpeg")})
	if err != nil {
		return errStorage
	}
	return nil
}
