CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	kind TEXT NOT NULL DEFAULT 'standard',
	scheduled_for DATE NULL,
	source_task_id BIGINT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	recurrence JSONB NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_kind ON tasks (kind);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_source_task_id_scheduled_for
	ON tasks (source_task_id, scheduled_for);
