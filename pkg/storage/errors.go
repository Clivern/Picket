// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package storage

import (
	"errors"
)

var (
	ErrUnsupportedProvider = errors.New("unsupported storage provider")
	ErrFileNotFound        = errors.New("file not found")
	ErrInvalidKey          = errors.New("invalid storage key")
)
