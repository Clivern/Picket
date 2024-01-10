// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	smithy "github.com/aws/smithy-go"
)

// S3Store keeps files in an S3-compatible bucket.
type S3Store struct {
	api    *awss3.Client
	config Config
}

// NewS3Store creates an S3-backed file store.
func NewS3Store(config Config) (*S3Store, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(
		context.Background(),
		awsconfig.WithRegion(config.S3.Region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				config.S3.AccessKeyId,
				config.S3.SecretAccessKey,
				"",
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("s3 storage load config: %w", err)
	}

	client := awss3.NewFromConfig(awsCfg, func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(config.S3.Endpoint)
		options.UsePathStyle = config.S3.UsePathStyle
	})

	return &S3Store{
		api:    client,
		config: config,
	}, nil
}

// Config returns the store configuration.
func (s *S3Store) Config() Config {
	return s.config
}

// Put uploads the stream to the given key, replacing any existing object.
// Non-seekable streams are buffered in memory first, because the SDK needs a known length.
func (s *S3Store) Put(ctx context.Context, key string, r io.Reader) (string, error) {
	err := validateKey(key)
	if err != nil {
		return "", err
	}

	body, ok := r.(io.ReadSeeker)
	if !ok {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			return "", fmt.Errorf("s3 storage read file: %w", readErr)
		}
		body = bytes.NewReader(data)
	}

	objectKey := s.objectKey(key)
	_, err = s.api.PutObject(ctx, &awss3.PutObjectInput{
		Bucket: aws.String(s.config.S3.Bucket),
		Key:    aws.String(objectKey),
		Body:   body,
	})
	if err != nil {
		return "", fmt.Errorf("s3 storage put file: %w", err)
	}

	return s.URI(key)
}

// Get streams the object at the given key. The caller must close the returned reader.
func (s *S3Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	err := validateKey(key)
	if err != nil {
		return nil, err
	}

	output, err := s.api.GetObject(ctx, &awss3.GetObjectInput{
		Bucket: aws.String(s.config.S3.Bucket),
		Key:    aws.String(s.objectKey(key)),
	})
	if err != nil {
		if isS3NotFound(err) {
			return nil, ErrFileNotFound
		}

		return nil, fmt.Errorf("s3 storage get file: %w", err)
	}

	return output.Body, nil
}

// Delete removes the object at the given key.
func (s *S3Store) Delete(ctx context.Context, key string) error {
	err := validateKey(key)
	if err != nil {
		return err
	}

	_, err = s.api.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket: aws.String(s.config.S3.Bucket),
		Key:    aws.String(s.objectKey(key)),
	})
	if err != nil {
		if isS3NotFound(err) {
			return ErrFileNotFound
		}

		return fmt.Errorf("s3 storage delete file: %w", err)
	}

	return nil
}

// URI returns the s3:// URI for a key.
func (s *S3Store) URI(key string) (string, error) {
	err := validateKey(key)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("s3://%s/%s", s.config.S3.Bucket, s.objectKey(key)), nil
}

// objectKey returns the bucket object key, prefixed when a prefix is configured.
func (s *S3Store) objectKey(key string) string {
	prefix := strings.Trim(s.config.S3.Prefix, "/")
	if prefix == "" {
		return key
	}

	return prefix + "/" + key
}

// isS3NotFound reports whether an error is an S3 not-found response.
func isS3NotFound(err error) bool {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound", "404":
			return true
		}
	}

	return false
}
