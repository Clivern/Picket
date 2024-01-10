// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package db

import (
	"database/sql"
	"time"
)

// Camera is the DB row for an IP camera in a workspace.
type Camera struct {
	Id          Id
	WorkspaceId Id
	Name        string
	Description string
	RTSPURL     string
	Recording   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CameraRepository is the interface for camera CRUD.
type CameraRepository interface {
	Create(camera *Camera) error
	Update(camera *Camera) error
	GetById(id Id) (*Camera, error)
	ListByWorkspace(workspaceId Id, limit, offset int) ([]*Camera, error)
	CountByWorkspace(workspaceId Id) (int64, error)
	ListAll() ([]*Camera, error)
	Delete(id Id) error
}

// CameraRepositoryPostgres implements CameraRepository for PostgreSQL
type CameraRepositoryPostgres struct {
	db *sql.DB
}

// NewCameraRepository returns the camera repository for the current driver
func NewCameraRepository(db *sql.DB) CameraRepository {
	return &CameraRepositoryPostgres{db: db}
}

// scanCamera maps a row into a camera. Column order must match the select list.
func scanCamera(camera *Camera) []any {
	return []any{
		&camera.Id,
		&camera.WorkspaceId,
		&camera.Name,
		&camera.Description,
		&camera.RTSPURL,
		&camera.Recording,
		&camera.CreatedAt,
		&camera.UpdatedAt,
	}
}

// Create inserts a camera and assigns its id
func (r *CameraRepositoryPostgres) Create(camera *Camera) error {
	id, err := NewId()
	if err != nil {
		return err
	}

	camera.Id = id

	_, err = r.db.Exec(
		`INSERT INTO cameras (id, workspace_id, name, description, rtsp_url, recording, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		camera.Id.String(),
		camera.WorkspaceId.String(),
		camera.Name,
		camera.Description,
		camera.RTSPURL,
		camera.Recording,
		camera.CreatedAt,
		camera.UpdatedAt,
	)

	return err
}

// Update saves a camera's name, RTSP URL and recording option
func (r *CameraRepositoryPostgres) Update(camera *Camera) error {
	_, err := r.db.Exec(
		`UPDATE cameras SET name = $2, description = $3, rtsp_url = $4, recording = $5, updated_at = $6 WHERE id = $1`,
		camera.Id.String(),
		camera.Name,
		camera.Description,
		camera.RTSPURL,
		camera.Recording,
		camera.UpdatedAt,
	)

	return err
}

// GetById returns a camera by id
func (r *CameraRepositoryPostgres) GetById(id Id) (*Camera, error) {
	return QueryOne(
		r.db,
		`SELECT id, workspace_id, name, description, rtsp_url, recording, created_at, updated_at
		FROM cameras
		WHERE id = $1`,
		scanCamera,
		id.String(),
	)
}

// ListByWorkspace returns a page of cameras of one workspace, oldest first
func (r *CameraRepositoryPostgres) ListByWorkspace(workspaceId Id, limit, offset int) ([]*Camera, error) {
	return QueryMany(
		r.db,
		`SELECT id, workspace_id, name, description, rtsp_url, recording, created_at, updated_at
		FROM cameras
		WHERE workspace_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3`,
		scanCamera,
		workspaceId.String(),
		limit,
		offset,
	)
}

// CountByWorkspace returns how many cameras a workspace has
func (r *CameraRepositoryPostgres) CountByWorkspace(workspaceId Id) (int64, error) {
	var total int64
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM cameras WHERE workspace_id = $1`,
		workspaceId.String(),
	).Scan(&total)

	return total, err
}

// ListAll returns every camera across workspaces, used to resume recording at startup
func (r *CameraRepositoryPostgres) ListAll() ([]*Camera, error) {
	return QueryMany(
		r.db,
		`SELECT id, workspace_id, name, description, rtsp_url, recording, created_at, updated_at
		FROM cameras
		ORDER BY created_at ASC`,
		scanCamera,
	)
}

// Delete removes a camera by id
func (r *CameraRepositoryPostgres) Delete(id Id) error {
	_, err := r.db.Exec(
		`DELETE FROM cameras WHERE id = $1`,
		id.String(),
	)

	return err
}
