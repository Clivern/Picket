CREATE TABLE IF NOT EXISTS camera_recordings (
	id UUID PRIMARY KEY,
	camera_id UUID NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
	file_path TEXT NOT NULL,
	size_bytes BIGINT NOT NULL DEFAULT 0,
	started_at TIMESTAMP NOT NULL,
	ended_at TIMESTAMP NULL,
	created_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
	updated_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
);
CREATE INDEX IF NOT EXISTS idx_camera_recordings_camera_id_started_at ON camera_recordings(camera_id, started_at DESC);
