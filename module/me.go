// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package module

import (
	"github.com/clivern/picket/db"
)

// MeUser is the signed-in user returned by /me.
type MeUser struct {
	Id    db.Id  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// MeResponse is returned by /me for the session user.
type MeResponse struct {
	PrincipalType string `json:"principalType"`
	User          MeUser `json:"user"`
}

// Me builds the /me response.
type Me struct{}

// NewMe creates a /me module.
func NewMe() *Me {
	return &Me{}
}

// GetBySession returns the session user.
func (m *Me) GetBySession(user *db.User) *MeResponse {
	return &MeResponse{
		PrincipalType: "session",
		User: MeUser{
			Id:    user.Id,
			Email: user.Email,
			Name:  user.Name,
			Role:  user.Role,
		},
	}
}
