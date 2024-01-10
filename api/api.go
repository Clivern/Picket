// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package api

import (
	"github.com/clivern/picket/db"
	"github.com/clivern/picket/module"
	"github.com/clivern/picket/pkg/recorder"
	"github.com/clivern/picket/pkg/resend"

	"github.com/spf13/viper"
)

// Instance is the process-wide API wired at server startup.
var Instance *API

// API holds shared application modules for HTTP handlers.
type API struct {
	Auth      *module.Auth
	Profile   *module.Profile
	Setup     *module.Setup
	Settings  *module.Settings
	Me        *module.Me
	User      *module.User
	Workspace *module.Workspace
	// WorkspaceMembers manages who belongs to a workspace and their roles
	WorkspaceMembers *module.WorkspaceMembers
	// Invite manages workspace invites sent to email addresses
	Invite *module.Invite
	// Camera manages IP cameras in a workspace and their recordings
	Camera *module.Camera
}

// New wires repositories and modules once for the process.
func New() *API {
	conn := db.GetDB()

	users := db.NewUserRepository(conn)
	sessions := db.NewSessionRepository(conn)
	configs := db.NewConfigRepository(conn)
	workspaces := db.NewWorkspaceRepository(conn)
	workspaceMembers := db.NewWorkspaceMemberRepository(conn)
	invites := db.NewUserInviteRepository(conn)
	cameras := db.NewCameraRepository(conn)

	a := &API{
		Auth:             module.NewAuth(users, sessions, configs),
		Profile:          module.NewProfile(users),
		Setup:            module.NewSetup(configs, users),
		Settings:         module.NewSettings(configs),
		Me:               module.NewMe(),
		User:             module.NewUser(users, sessions, resend.NewMailer()),
		Workspace:        module.NewWorkspace(workspaces),
		WorkspaceMembers: module.NewWorkspaceMembers(workspaceMembers, workspaces, users),
		Invite:           module.NewInvite(invites, users, workspaces, workspaceMembers, resend.NewMailer()),
		Camera:           module.NewCamera(cameras, workspaces, recorder.New(viper.GetString("app.recordings.path"))),
	}

	Instance = a

	return a
}
