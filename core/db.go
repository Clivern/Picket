// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package core

import (
	"github.com/clivern/picket/db"

	"github.com/samber/lo"
	"github.com/spf13/viper"
)

// Database holds the database configuration
type Database struct {
	ReadWrite       bool   `mapstructure:"read_write"`
	Driver          string `mapstructure:"driver"`
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"name"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// ReadWriteDatabase returns the database entry marked read_write: true.
func ReadWriteDatabase() db.DatabaseConfig {
	var databases []Database

	_ = viper.UnmarshalKey("app.database", &databases)

	database, _ := lo.Find(databases, func(d Database) bool {
		return d.ReadWrite
	})

	return database.DBConfig()
}

// ReadOnlyDatabase returns the database entries marked read_write: false.
func ReadOnlyDatabase() []db.DatabaseConfig {
	var databases []Database

	_ = viper.UnmarshalKey("app.database", &databases)

	ro := []db.DatabaseConfig{}

	for _, database := range databases {
		if !database.ReadWrite {
			ro = append(ro, database.DBConfig())
		}
	}

	return ro
}

// DBConfig converts a core database config to a db package config.
func (d Database) DBConfig() db.DatabaseConfig {
	return db.DatabaseConfig{
		Driver:          d.Driver,
		Host:            d.Host,
		Port:            d.Port,
		Username:        d.Username,
		Password:        d.Password,
		Database:        d.Database,
		MaxOpenConns:    d.MaxOpenConns,
		MaxIdleConns:    d.MaxIdleConns,
		ConnMaxLifetime: d.ConnMaxLifetime,
	}
}
