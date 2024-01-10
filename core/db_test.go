// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package core

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestUnitDatabaseList(t *testing.T) {
	viper.Reset()
	defer viper.Reset()

	viper.Set("app.database", []map[string]any{
		{"read_write": true, "driver": "postgres", "host": "primary", "port": "5432", "name": "picket", "max_open_conns": 25},
		{"read_write": false, "driver": "postgres", "host": "replica", "port": 5433, "name": "picket", "max_open_conns": 10},
	})

	t.Run("read write is the rw true entry", func(t *testing.T) {
		rw := ReadWriteDatabase()

		assert.Equal(t, "primary", rw.Host)
		assert.Equal(t, 5432, rw.Port)
		assert.Equal(t, 25, rw.MaxOpenConns)
	})

	t.Run("read only are the rw false entries", func(t *testing.T) {
		ro := ReadOnlyDatabase()

		assert.Len(t, ro, 1)
		assert.Equal(t, "replica", ro[0].Host)
		assert.Equal(t, 5433, ro[0].Port)
	})
}
