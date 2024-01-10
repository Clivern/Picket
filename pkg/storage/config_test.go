// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package storage

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitGetConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.Set("app.storage.provider", "s3")
	viper.Set("app.storage.local.path", "/data")
	viper.Set("app.storage.s3.bucket", "recordings")
	viper.Set("app.storage.s3.region", "us-east-1")
	viper.Set("app.storage.s3.endpoint", "http://localhost:9000")
	viper.Set("app.storage.s3.access_key_id", "ak")
	viper.Set("app.storage.s3.secret_access_key", "sk")
	viper.Set("app.storage.s3.use_path_style", true)
	viper.Set("app.storage.s3.prefix", "picket/")

	cfg := GetConfig()
	assert.Equal(t, "s3", cfg.Provider)
	assert.Equal(t, "/data", cfg.Local.Path)
	assert.Equal(t, "recordings", cfg.S3.Bucket)
	assert.Equal(t, "us-east-1", cfg.S3.Region)
	assert.Equal(t, "http://localhost:9000", cfg.S3.Endpoint)
	assert.Equal(t, "ak", cfg.S3.AccessKeyId)
	assert.Equal(t, "sk", cfg.S3.SecretAccessKey)
	assert.True(t, cfg.S3.UsePathStyle)
	assert.Equal(t, "picket/", cfg.S3.Prefix)
}

func TestUnitValidateKey(t *testing.T) {
	valid := []string{"a.txt", "cameras/1/recordings/seg-01.mp4"}
	for _, key := range valid {
		assert.NoError(t, validateKey(key), key)
	}

	invalid := []string{"", "/etc/passwd", "../x", "a/../../x", "..", ".", `a\b`}
	for _, key := range invalid {
		assert.ErrorIs(t, validateKey(key), ErrInvalidKey, key)
	}
}

func TestUnitLocalStore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := NewLocalStore(Config{Local: LocalConfig{Path: dir}})
	require.NoError(t, err)
	assert.Equal(t, dir, store.Config().Local.Path)

	uri, err := store.Put(ctx, "cameras/1/seg-01.mp4", strings.NewReader("hello"))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(uri, "file://"))

	reader, err := store.Get(ctx, "cameras/1/seg-01.mp4")
	require.NoError(t, err)
	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	assert.Equal(t, "hello", string(data))

	fileURI, err := store.URI("cameras/1/seg-01.mp4")
	require.NoError(t, err)
	assert.Equal(t, uri, fileURI)

	require.NoError(t, store.Delete(ctx, "cameras/1/seg-01.mp4"))
	_, err = store.Get(ctx, "cameras/1/seg-01.mp4")
	assert.ErrorIs(t, err, ErrFileNotFound)
	assert.ErrorIs(t, store.Delete(ctx, "cameras/1/seg-01.mp4"), ErrFileNotFound)
}

func TestUnitLocalStoreRejectsBadKeys(t *testing.T) {
	store, err := NewLocalStore(Config{Local: LocalConfig{Path: t.TempDir()}})
	require.NoError(t, err)

	_, err = store.Put(context.Background(), "../escape.txt", strings.NewReader("x"))
	assert.ErrorIs(t, err, ErrInvalidKey)
}

func TestUnitS3ObjectKey(t *testing.T) {
	withPrefix := &S3Store{config: Config{S3: S3Config{Prefix: "/picket/"}}}
	assert.Equal(t, "picket/a/b.mp4", withPrefix.objectKey("a/b.mp4"))

	noPrefix := &S3Store{config: Config{S3: S3Config{}}}
	assert.Equal(t, "a/b.mp4", noPrefix.objectKey("a/b.mp4"))
}
