// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package api

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/clivern/picket/db"
	"github.com/clivern/picket/locale"
	"github.com/clivern/picket/module"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
)

// ListCamerasAction returns the cameras of a workspace the authenticated user belongs to.
func (a *API) ListCamerasAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))

	user, _ := a.GetUser(r)

	cameras, err := a.Camera.ListCameras(user.Id, workspaceId)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to list cameras")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_list_cameras"),
		})
		return
	}

	a.WriteJSON(w, http.StatusOK, map[string]any{
		"cameras": lo.Map(cameras, func(camera *db.Camera, _ int) map[string]any {
			return cameraResponse(a, camera)
		}),
	})
}

// CreateCameraAction adds a camera to a workspace and starts recording it.
func (a *API) CreateCameraAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))

	var req module.CameraRequest
	err := a.DecodeAndValidate(r, &req)
	if err != nil {
		a.WriteValidationError(w, err)
		return
	}

	user, _ := a.GetUser(r)

	camera, err := a.Camera.CreateCamera(user.Id, workspaceId, &req)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
			{module.ErrWorkspaceForbidden, http.StatusForbidden, locale.TR(r, "workspace_forbidden")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("workspaceId", workspaceId.String()).
			Msg("Failed to create camera")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_create_camera"),
		})
		return
	}

	a.WriteJSON(w, http.StatusCreated, cameraResponse(a, camera))
}

// GetCameraAction returns one camera of a workspace the authenticated user belongs to.
func (a *API) GetCameraAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))
	cameraId := db.Id(chi.URLParam(r, "cameraId"))

	user, _ := a.GetUser(r)

	camera, err := a.Camera.GetCamera(user.Id, workspaceId, cameraId)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
			{module.ErrCameraNotFound, http.StatusNotFound, locale.TR(r, "camera_not_found")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to get camera")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_get_camera"),
		})
		return
	}

	a.WriteJSON(w, http.StatusOK, cameraResponse(a, camera))
}

// UpdateCameraAction changes a camera's name and RTSP URL and restarts its recording.
func (a *API) UpdateCameraAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))
	cameraId := db.Id(chi.URLParam(r, "cameraId"))

	var req module.CameraRequest
	err := a.DecodeAndValidate(r, &req)
	if err != nil {
		a.WriteValidationError(w, err)
		return
	}

	user, _ := a.GetUser(r)

	camera, err := a.Camera.UpdateCamera(user.Id, workspaceId, cameraId, &req)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
			{module.ErrWorkspaceForbidden, http.StatusForbidden, locale.TR(r, "workspace_forbidden")},
			{module.ErrCameraNotFound, http.StatusNotFound, locale.TR(r, "camera_not_found")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to update camera")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_update_camera"),
		})
		return
	}

	a.WriteJSON(w, http.StatusOK, cameraResponse(a, camera))
}

// DeleteCameraAction stops recording a camera and removes it from the workspace.
func (a *API) DeleteCameraAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))
	cameraId := db.Id(chi.URLParam(r, "cameraId"))

	user, _ := a.GetUser(r)

	err := a.Camera.DeleteCamera(user.Id, workspaceId, cameraId)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
			{module.ErrWorkspaceForbidden, http.StatusForbidden, locale.TR(r, "workspace_forbidden")},
			{module.ErrCameraNotFound, http.StatusNotFound, locale.TR(r, "camera_not_found")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to delete camera")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_delete_camera"),
		})
		return
	}

	a.WriteJSON(w, http.StatusOK, map[string]any{
		"successMessage": locale.TR(r, "camera_deleted_successfully"),
	})
}

// ServeCameraLiveAction serves the HLS playlist and segments of a camera to workspace members.
func (a *API) ServeCameraLiveAction(w http.ResponseWriter, r *http.Request) {
	workspaceId := db.Id(chi.URLParam(r, "workspaceId"))
	cameraId := db.Id(chi.URLParam(r, "cameraId"))
	file := chi.URLParam(r, "file")

	user, _ := a.GetUser(r)

	_, err := a.Camera.GetCamera(user.Id, workspaceId, cameraId)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrWorkspaceNotFound, http.StatusNotFound, locale.TR(r, "workspace_not_found")},
			{module.ErrCameraNotFound, http.StatusNotFound, locale.TR(r, "camera_not_found")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("cameraId", cameraId.String()).
			Msg("Failed to load camera for live view")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_get_camera"),
		})
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(a.Camera.LiveDir(cameraId), filepath.Base(file)))
}

// cameraResponse is the JSON shape of a camera.
func cameraResponse(a *API, camera *db.Camera) map[string]any {
	status := "offline"
	if a.Camera.IsLive(camera.Id) {
		status = "live"
	}

	return map[string]any{
		"id":          camera.Id,
		"workspaceId": camera.WorkspaceId,
		"name":        camera.Name,
		"description": camera.Description,
		"status":      status,
		"recording":   camera.Recording,
		"createdAt":   camera.CreatedAt.UTC().Format(time.RFC3339),
		"updatedAt":   camera.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
