// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package module

import (
	"errors"
	"fmt"
	"time"

	"github.com/clivern/picket/db"
	"github.com/clivern/picket/pkg/util"

	"github.com/rs/zerolog/log"
)

var (
	ErrWorkspaceMemberNotFound = errors.New("workspace member not found")
	ErrWorkspaceOwnerProtected = errors.New("workspace owner cannot be changed or removed")
	ErrWorkspaceMemberExists   = errors.New("user is already a workspace member")
	ErrFailedListCandidates    = errors.New("failed list member candidates")
	ErrFailedAddMember         = errors.New("failed add workspace member")
)

// MaxMemberCandidates caps the dropdown of users that can be added to a workspace.
const MaxMemberCandidates = 500

// AddWorkspaceMemberRequest is the body for adding an existing user to a workspace.
type AddWorkspaceMemberRequest struct {
	UserId db.Id  `json:"userId" validate:"required" label:"User"`
	Role   string `json:"role" validate:"required,oneof=admin regular readonly" label:"Role"`
}

// WorkspaceMemberCandidateResponse is an existing user who can be added to a workspace.
type WorkspaceMemberCandidateResponse struct {
	UserId db.Id  `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

// UpdateWorkspaceMemberRequest is the body for changing a member's role.
type UpdateWorkspaceMemberRequest struct {
	Role string `json:"role" validate:"required,oneof=admin regular readonly" label:"Role"`
}

// WorkspaceMemberResponse is a workspace member shaped for API responses.
type WorkspaceMemberResponse struct {
	UserId    db.Id  `json:"userId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Avatar    string `json:"avatar"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ListWorkspaceMembersResult is a page of workspace members.
type ListWorkspaceMembersResult struct {
	Members []*WorkspaceMemberResponse
	Total   int64
}

// WorkspaceMembers manages who belongs to a workspace and with which role.
type WorkspaceMembers struct {
	WorkspaceMemberRepository db.WorkspaceMemberRepository
	WorkspaceRepository       db.WorkspaceRepository
	UserRepository            db.UserRepository
}

// NewWorkspaceMembers creates a workspace membership module with the given repositories.
func NewWorkspaceMembers(
	members db.WorkspaceMemberRepository,
	workspaces db.WorkspaceRepository,
	users db.UserRepository,
) *WorkspaceMembers {
	return &WorkspaceMembers{
		WorkspaceMemberRepository: members,
		WorkspaceRepository:       workspaces,
		UserRepository:            users,
	}
}

// ListMembers returns a page of a workspace's members.
func (m *WorkspaceMembers) ListMembers(workspaceId db.Id, user *db.User, limit, offset int) (*ListWorkspaceMembersResult, error) {
	if user != nil {
		membership, err := m.WorkspaceRepository.GetForUser(workspaceId, user.Id)
		if err != nil {
			log.Error().
				Err(err).
				Str("userId", user.Id.String()).
				Str("workspaceId", workspaceId.String()).
				Msg("Failed to get workspace membership")
			return nil, err
		}
		if membership == nil {
			return nil, ErrWorkspaceNotFound
		}
	}

	total, err := m.WorkspaceMemberRepository.CountByWorkspaceId(workspaceId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to count workspace members")
		return nil, err
	}

	members, err := m.WorkspaceMemberRepository.ListByWorkspaceId(workspaceId, limit, offset)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to list workspace members")
		return nil, err
	}

	list := make([]*WorkspaceMemberResponse, 0, len(members))
	for _, item := range members {
		list = append(list, &WorkspaceMemberResponse{
			UserId:    item.UserId,
			Name:      item.Name,
			Email:     item.Email,
			Avatar:    util.GravatarURL(item.Email, 80),
			Role:      item.Role,
			CreatedAt: item.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt: item.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}

	return &ListWorkspaceMembersResult{Members: list, Total: total}, nil
}

// UpdateMemberRole changes the role of a member. The owner's role cannot be changed.
func (m *WorkspaceMembers) UpdateMemberRole(workspaceId db.Id, user *db.User, memberUserId db.Id, req *UpdateWorkspaceMemberRequest) (*WorkspaceMemberResponse, error) {
	err := requireWorkspaceManager(m.WorkspaceRepository, workspaceId, user.Id)
	if err != nil {
		return nil, err
	}

	member, err := m.WorkspaceMemberRepository.GetByWorkspaceAndUser(workspaceId, memberUserId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace member")
		return nil, err
	}
	if member == nil {
		return nil, ErrWorkspaceMemberNotFound
	}
	if member.Role == db.WorkspaceRoleOwner {
		return nil, ErrWorkspaceOwnerProtected
	}

	err = m.WorkspaceMemberRepository.UpdateRole(workspaceId, memberUserId, req.Role)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Str("memberUserId", memberUserId.String()).
			Msg("Failed to update workspace member role")
		return nil, fmt.Errorf("update workspace member role: %w", err)
	}

	log.Info().
		Str("userId", user.Id.String()).
		Str("workspaceId", workspaceId.String()).
		Str("memberUserId", memberUserId.String()).
		Str("role", req.Role).
		Msg("Workspace member role updated")

	updated, err := m.WorkspaceMemberRepository.GetByWorkspaceAndUser(workspaceId, memberUserId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get updated workspace member")
		return nil, err
	}

	return &WorkspaceMemberResponse{
		UserId:    updated.UserId,
		Name:      updated.Name,
		Email:     updated.Email,
		Avatar:    util.GravatarURL(updated.Email, 80),
		Role:      updated.Role,
		CreatedAt: updated.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: updated.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}

// RemoveMember removes a member from the workspace. The owner cannot be removed.
func (m *WorkspaceMembers) RemoveMember(workspaceId db.Id, user *db.User, memberUserId db.Id) error {
	err := requireWorkspaceManager(m.WorkspaceRepository, workspaceId, user.Id)
	if err != nil {
		return err
	}

	member, err := m.WorkspaceMemberRepository.GetByWorkspaceAndUser(workspaceId, memberUserId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace member")
		return err
	}
	if member == nil {
		return ErrWorkspaceMemberNotFound
	}
	if member.Role == db.WorkspaceRoleOwner {
		return ErrWorkspaceOwnerProtected
	}

	err = m.WorkspaceMemberRepository.Delete(workspaceId, memberUserId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Str("memberUserId", memberUserId.String()).
			Msg("Failed to remove workspace member")
		return fmt.Errorf("remove workspace member: %w", err)
	}

	log.Info().
		Str("userId", user.Id.String()).
		Str("workspaceId", workspaceId.String()).
		Str("memberUserId", memberUserId.String()).
		Msg("Workspace member removed")

	return nil
}

// requireWorkspaceManager returns an error unless the user is an owner or admin of the workspace.
func requireWorkspaceManager(workspaces db.WorkspaceRepository, workspaceId db.Id, userId db.Id) error {
	membership, err := workspaces.GetForUser(workspaceId, userId)
	if err != nil {
		return fmt.Errorf("get workspace membership: %w", err)
	}
	if membership == nil {
		return ErrWorkspaceNotFound
	}
	if membership.Role != db.WorkspaceRoleOwner && membership.Role != db.WorkspaceRoleAdmin {
		return ErrWorkspaceForbidden
	}

	return nil
}

// ListMemberCandidates returns up to 500 active users who are not yet members of the workspace. Owners and admins may do this.
func (m *WorkspaceMembers) ListMemberCandidates(workspaceId db.Id, user *db.User) ([]*WorkspaceMemberCandidateResponse, error) {
	err := requireWorkspaceManager(m.WorkspaceRepository, workspaceId, user.Id)
	if err != nil {
		return nil, err
	}

	users, err := m.UserRepository.ListNotInWorkspace(workspaceId, MaxMemberCandidates)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to list member candidates")
		return nil, fmt.Errorf("%w: %v", ErrFailedListCandidates, err)
	}

	list := make([]*WorkspaceMemberCandidateResponse, 0, len(users))
	for _, item := range users {
		list = append(list, &WorkspaceMemberCandidateResponse{
			UserId: item.Id,
			Name:   item.Name,
			Email:  item.Email,
		})
	}

	return list, nil
}

// AddMember adds an existing active user to a workspace with the given role. Owners and admins may do this.
func (m *WorkspaceMembers) AddMember(workspaceId db.Id, user *db.User, req *AddWorkspaceMemberRequest) (*WorkspaceMemberResponse, error) {
	err := requireWorkspaceManager(m.WorkspaceRepository, workspaceId, user.Id)
	if err != nil {
		return nil, err
	}

	target, err := m.UserRepository.GetById(req.UserId)
	if err != nil {
		log.Error().
			Err(err).
			Str("userId", req.UserId.String()).
			Msg("Failed to get user to add")
		return nil, fmt.Errorf("%w: %v", ErrFailedAddMember, err)
	}
	if target == nil || !target.IsActive {
		return nil, ErrUserNotFound
	}

	existing, err := m.WorkspaceMemberRepository.GetByWorkspaceAndUser(workspaceId, target.Id)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return nil, fmt.Errorf("%w: %v", ErrFailedAddMember, err)
	}
	if existing != nil {
		return nil, ErrWorkspaceMemberExists
	}

	err = m.WorkspaceMemberRepository.Create(workspaceId, target.Id, req.Role)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Str("userId", target.Id.String()).
			Msg("Failed to add workspace member")
		return nil, fmt.Errorf("%w: %v", ErrFailedAddMember, err)
	}

	member, err := m.WorkspaceMemberRepository.GetByWorkspaceAndUser(workspaceId, target.Id)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFailedAddMember, err)
	}

	return &WorkspaceMemberResponse{
		UserId:    member.UserId,
		Name:      member.Name,
		Email:     member.Email,
		Avatar:    util.GravatarURL(member.Email, 80),
		Role:      member.Role,
		CreatedAt: member.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: member.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}
