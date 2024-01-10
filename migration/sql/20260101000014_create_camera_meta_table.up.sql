CREATE TABLE IF NOT EXISTS camera_meta (
	id UUID PRIMARY KEY,
	camera_id UUID NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
	key VARCHAR(60) NOT NULL,
	value JSONB,
	created_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
	updated_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP AT TIME ZONE 'UTC'),
	UNIQUE (camera_id, key)
);
CREATE INDEX IF NOT EXISTS idx_camera_meta_camera_id_key ON camera_meta(camera_id, key);
