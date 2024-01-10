// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package module

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/clivern/picket/db"
	"github.com/clivern/picket/pkg/recorder"
	"github.com/clivern/picket/pkg/util"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

var (
	ErrCameraNotFound = errors.New("camera not found")
)

// CameraRequest is the body for adding a camera.
type CameraRequest struct {
	Name        string `json:"name" validate:"required,max=60" label:"Name"`
	Description string `json:"description" validate:"max=255" label:"Description"`
	RTSPURL     string `json:"rtspUrl" validate:"required,startswith=rtsp://,max=1024" label:"RTSP URL"`
	Recording   bool   `json:"recording"`
}

// Camera manages IP cameras in a workspace and their recordings.
type Camera struct {
	CameraRepository    db.CameraRepository
	WorkspaceRepository db.WorkspaceRepository
	Recorder            *recorder.Recorder
}

// NewCamera creates a camera module with the given repositories and cam.
func NewCamera(cameras db.CameraRepository, workspaces db.WorkspaceRepository, rec *recorder.Recorder) *Camera {
	return &Camera{
		CameraRepository:    cameras,
		WorkspaceRepository: workspaces,
		Recorder:            rec,
	}
}

// CreateCamera stores a camera with its RTSP URL encrypted, then starts recording it.
func (c *Camera) CreateCamera(userId db.Id, workspaceId db.Id, req *CameraRequest) (*db.Camera, error) {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return nil, fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}

	if workspace.Role == db.WorkspaceRoleReadOnly {
		return nil, ErrWorkspaceForbidden
	}

	encrypted, err := util.Encrypt(viper.GetString("app.encryption.key"), req.RTSPURL)
	if err != nil {
		log.Error().
			Err(err).
			Msg("Failed to encrypt camera RTSP URL")
		return nil, fmt.Errorf("encrypt rtsp url: %w", err)
	}

	now := time.Now().UTC()

	camera := &db.Camera{
		WorkspaceId: workspaceId,
		Name:        req.Name,
		Description: req.Description,
		RTSPURL:     encrypted,
		Recording:   req.Recording,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err = c.CameraRepository.Create(camera)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to create camera")
		return nil, fmt.Errorf("create camera: %w", err)
	}

	err = c.Recorder.Start(camera.Id.String(), req.RTSPURL, req.Recording)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", camera.Id.String()).
			Msg("Failed to start camera recording")
		return nil, fmt.Errorf("start camera recording: %w", err)
	}

	return camera, nil
}

// UpdateCamera changes a camera's name, RTSP URL and recording option, then applies them to its recording.
func (c *Camera) UpdateCamera(userId db.Id, workspaceId db.Id, cameraId db.Id, req *CameraRequest) (*db.Camera, error) {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return nil, fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}

	if workspace.Role == db.WorkspaceRoleReadOnly {
		return nil, ErrWorkspaceForbidden
	}

	camera, err := c.GetCamera(userId, workspaceId, cameraId)
	if err != nil {
		return nil, err
	}

	encrypted, err := util.Encrypt(viper.GetString("app.encryption.key"), req.RTSPURL)
	if err != nil {
		log.Error().
			Err(err).
			Msg("Failed to encrypt camera RTSP URL")
		return nil, fmt.Errorf("encrypt rtsp url: %w", err)
	}

	camera.Name = req.Name
	camera.Description = req.Description
	camera.RTSPURL = encrypted
	camera.Recording = req.Recording
	camera.UpdatedAt = time.Now().UTC()

	err = c.CameraRepository.Update(camera)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to update camera")
		return nil, fmt.Errorf("update camera: %w", err)
	}

	err = c.Recorder.Start(camera.Id.String(), req.RTSPURL, req.Recording)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to restart camera recording")
		return nil, fmt.Errorf("restart camera recording: %w", err)
	}

	return camera, nil
}

// ListCamerasResult is one page of a workspace's cameras with the total count.
type ListCamerasResult struct {
	Cameras []*db.Camera
	Total   int64
}

// ListCameras returns a page of the cameras of a workspace the user belongs to.
func (c *Camera) ListCameras(userId db.Id, workspaceId db.Id, limit, offset int) (*ListCamerasResult, error) {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return nil, fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}

	total, err := c.CameraRepository.CountByWorkspace(workspaceId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to count cameras")
		return nil, fmt.Errorf("count cameras: %w", err)
	}

	cameras, err := c.CameraRepository.ListByWorkspace(workspaceId, limit, offset)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to list cameras")
		return nil, fmt.Errorf("list cameras: %w", err)
	}

	return &ListCamerasResult{Cameras: cameras, Total: total}, nil
}

// GetCamera returns one camera of a workspace the user belongs to.
func (c *Camera) GetCamera(userId db.Id, workspaceId db.Id, cameraId db.Id) (*db.Camera, error) {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return nil, fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}

	camera, err := c.CameraRepository.GetById(cameraId)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to get camera")
		return nil, fmt.Errorf("get camera: %w", err)
	}

	if camera == nil || camera.WorkspaceId != workspaceId {
		return nil, ErrCameraNotFound
	}

	return camera, nil
}

// DeleteCamera stops recording a camera and removes it. Recorded footage on disk is kept.
func (c *Camera) DeleteCamera(userId db.Id, workspaceId db.Id, cameraId db.Id) error {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return ErrWorkspaceNotFound
	}

	if workspace.Role == db.WorkspaceRoleReadOnly {
		return ErrWorkspaceForbidden
	}

	camera, err := c.GetCamera(userId, workspaceId, cameraId)
	if err != nil {
		return err
	}

	c.Recorder.Stop(camera.Id.String())

	err = c.CameraRepository.Delete(camera.Id)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to delete camera")
		return fmt.Errorf("delete camera: %w", err)
	}

	return nil
}

// ResumeCameras starts every stored camera's live stream, and recording where it is turned on. Used at server startup.
func (c *Camera) ResumeCameras() error {
	cameras, err := c.CameraRepository.ListAll()
	if err != nil {
		return fmt.Errorf("list cameras: %w", err)
	}

	for _, camera := range cameras {
		rtspURL, err := util.Decrypt(viper.GetString("app.encryption.key"), camera.RTSPURL)
		if err != nil {
			return fmt.Errorf("decrypt rtsp url: %w", err)
		}

		err = c.Recorder.Start(camera.Id.String(), rtspURL, camera.Recording)
		if err != nil {
			return fmt.Errorf("start camera recording: %w", err)
		}
	}

	return nil
}

// IsLive reports whether a camera's stream is currently running.
func (c *Camera) IsLive(cameraId db.Id) bool {
	return c.Recorder.IsRunning(cameraId.String())
}

// StopAll stops every camera's recording, used at server shutdown.
func (c *Camera) StopAll() {
	c.Recorder.StopAll()
}

// LiveDir is the folder holding a camera's HLS live playlist and segments.
func (c *Camera) LiveDir(cameraId db.Id) string {
	return filepath.Join(c.Recorder.CameraDir(cameraId.String()), "live")
}

// RTSPURLForEditor returns the decrypted RTSP URL of a camera for owners, admins and regular members.
// It returns an empty string for read-only members, who may not see the URL.
func (c *Camera) RTSPURLForEditor(userId db.Id, workspaceId db.Id, camera *db.Camera) (string, error) {
	workspace, err := c.WorkspaceRepository.GetForUser(workspaceId, userId)
	if err != nil {
		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to get workspace membership")
		return "", fmt.Errorf("get workspace: %w", err)
	}

	if workspace == nil {
		return "", ErrWorkspaceNotFound
	}

	if workspace.Role == db.WorkspaceRoleReadOnly {
		return "", nil
	}

	rtspURL, err := util.Decrypt(viper.GetString("app.encryption.key"), camera.RTSPURL)
	if err != nil {
		log.Error().
			Err(err).
			Str("cameraId", camera.Id.String()).
			Msg("Failed to decrypt camera RTSP URL")
		return "", fmt.Errorf("decrypt rtsp url: %w", err)
	}

	return rtspURL, nil
}
