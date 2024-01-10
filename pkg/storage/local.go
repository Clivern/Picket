// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/clivern/picket/pkg/util"
)

// LocalStore keeps files on the local filesystem under Config.Local.Path.
type LocalStore struct {
	config Config
}

// NewLocalStore creates a filesystem-backed file store.
func NewLocalStore(config Config) (*LocalStore, error) {
	err := util.EnsureDir(config.Local.Path, 0o755)
	if err != nil {
		return nil, fmt.Errorf("local storage ensure dir: %w", err)
	}

	return &LocalStore{config: config}, nil
}

// Config returns the store configuration.
func (s *LocalStore) Config() Config {
	return s.config
}

// Put writes the stream to the given key, replacing any existing file.
func (s *LocalStore) Put(_ context.Context, key string, r io.Reader) (string, error) {
	err := validateKey(key)
	if err != nil {
		return "", err
	}

	path := s.objectPath(key)
	err = util.EnsureDir(filepath.Dir(path), 0o755)
	if err != nil {
		return "", fmt.Errorf("local storage ensure dir: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("local storage put file: %w", err)
	}

	_, err = io.Copy(file, r)
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return "", fmt.Errorf("local storage put file: %w", err)
	}

	return s.URI(key)
}

// Get opens the file at the given key. The caller must close the returned reader.
func (s *LocalStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	err := validateKey(key)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(s.objectPath(key))
	if os.IsNotExist(err) {
		return nil, ErrFileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("local storage get file: %w", err)
	}

	return file, nil
}

// Delete removes the file at the given key.
func (s *LocalStore) Delete(_ context.Context, key string) error {
	err := validateKey(key)
	if err != nil {
		return err
	}

	err = os.Remove(s.objectPath(key))
	if os.IsNotExist(err) {
		return ErrFileNotFound
	}
	if err != nil {
		return fmt.Errorf("local storage delete file: %w", err)
	}

	return nil
}

// URI returns the file:// URI for a key.
func (s *LocalStore) URI(key string) (string, error) {
	err := validateKey(key)
	if err != nil {
		return "", err
	}

	return "file://" + filepath.ToSlash(s.objectPath(key)), nil
}

// objectPath returns the filesystem path for a key.
func (s *LocalStore) objectPath(key string) string {
	return filepath.Join(s.config.Local.Path, filepath.FromSlash(key))
}
