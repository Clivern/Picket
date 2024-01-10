CREATE TABLE IF NOT EXISTS camera_events (
	id UUID PRIMARY KEY,
	camera_id UUID NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
	type VARCHAR(60) NOT NULL,
	data JSONB,
	occurred_at TIMESTAMP NOT NULL,
	created_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
);
CREATE INDEX IF NOT EXISTS idx_camera_events_camera_id_occurred_at ON camera_events(camera_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_camera_events_type ON camera_events(type);
