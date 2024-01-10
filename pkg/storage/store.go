// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package storage

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"
)

// Store persists files under slash-separated keys, such as "cameras/{id}/recordings/{name}.mp4".
type Store interface {
	Config() Config
	Put(ctx context.Context, key string, r io.Reader) (string, error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	URI(key string) (string, error)
}

// New returns a file store from app.storage config.
func New() (Store, error) {
	return NewFromConfig(GetConfig())
}

// NewFromConfig returns a file store for the given configuration.
func NewFromConfig(config Config) (Store, error) {
	switch config.Provider {
	case "local":
		return NewLocalStore(config)
	case "s3":
		return NewS3Store(config)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedProvider, config.Provider)
	}
}

// validateKey rejects keys that are empty, absolute, or escape the store root.
func validateKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return fmt.Errorf("%w: %q", ErrInvalidKey, key)
	}

	clean := path.Clean(key)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("%w: %q", ErrInvalidKey, key)
	}

	return nil
}
