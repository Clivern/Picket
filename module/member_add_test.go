// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package module

import (
	"testing"

	"github.com/clivern/picket/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAddMemberModule(callerRole string) (*WorkspaceMembers, *fakeMembers) {
	members := &fakeMembers{members: map[db.Id]*db.WorkspaceMember{
		"u-owner":  {UserId: "u-owner", Role: db.WorkspaceRoleOwner},
		"u-member": {UserId: "u-member", Name: "Member", Email: "member@example.com", Role: db.WorkspaceRoleRegular},
	}}
	workspaces := &fakeWorkspaces{
		workspaces: map[db.Id]*db.Workspace{"w-1": {Id: "w-1", Name: "Platform"}},
		roles:      map[db.Id]string{"w-1": callerRole},
	}
	users := &fakeUsers{byId: map[db.Id]*db.User{
		"u-owner":  {Id: "u-owner", Name: "Owner", IsActive: true},
		"u-member": {Id: "u-member", Name: "Member", Email: "member@example.com", IsActive: true},
		"u-new":    {Id: "u-new", Name: "New", Email: "new@example.com", IsActive: true},
		"u-off":    {Id: "u-off", Name: "Off", Email: "off@example.com", IsActive: false},
	}}

	return NewWorkspaceMembers(members, workspaces, users), members
}

func TestUnitAddWorkspaceMember(t *testing.T) {
	caller := &db.User{Id: "u-owner"}

	t.Run("adds an existing active user", func(t *testing.T) {
		module, members := newAddMemberModule(db.WorkspaceRoleOwner)
		member, err := module.AddMember("w-1", caller, &AddWorkspaceMemberRequest{UserId: "u-new", Role: db.WorkspaceRoleRegular})
		require.NoError(t, err)
		assert.Equal(t, db.Id("u-new"), member.UserId)
		assert.Equal(t, db.WorkspaceRoleRegular, members.members["u-new"].Role)
	})

	t.Run("rejects a caller who is not an owner or admin", func(t *testing.T) {
		module, _ := newAddMemberModule(db.WorkspaceRoleRegular)
		_, err := module.AddMember("w-1", caller, &AddWorkspaceMemberRequest{UserId: "u-new", Role: db.WorkspaceRoleRegular})
		assert.ErrorIs(t, err, ErrWorkspaceForbidden)
	})

	t.Run("rejects an unknown or inactive user", func(t *testing.T) {
		module, _ := newAddMemberModule(db.WorkspaceRoleOwner)
		_, err := module.AddMember("w-1", caller, &AddWorkspaceMemberRequest{UserId: "u-missing", Role: db.WorkspaceRoleRegular})
		assert.ErrorIs(t, err, ErrUserNotFound)

		_, err = module.AddMember("w-1", caller, &AddWorkspaceMemberRequest{UserId: "u-off", Role: db.WorkspaceRoleRegular})
		assert.ErrorIs(t, err, ErrUserNotFound)
	})

	t.Run("rejects a user who is already a member", func(t *testing.T) {
		module, _ := newAddMemberModule(db.WorkspaceRoleOwner)
		_, err := module.AddMember("w-1", caller, &AddWorkspaceMemberRequest{UserId: "u-member", Role: db.WorkspaceRoleAdmin})
		assert.ErrorIs(t, err, ErrWorkspaceMemberExists)
	})
}

func TestUnitListMemberCandidates(t *testing.T) {
	caller := &db.User{Id: "u-owner"}

	module, _ := newAddMemberModule(db.WorkspaceRoleAdmin)
	list, err := module.ListMemberCandidates("w-1", caller)
	require.NoError(t, err)
	for _, item := range list {
		assert.NotEqual(t, db.Id("u-off"), item.UserId, "inactive users are not candidates")
	}

	module, _ = newAddMemberModule(db.WorkspaceRoleRegular)
	_, err = module.ListMemberCandidates("w-1", caller)
	assert.ErrorIs(t, err, ErrWorkspaceForbidden)
}
