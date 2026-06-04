package database

import (
	"context"
	"log"
)

// Migrate applies minimal schema needed for the MVP+ features described in the spec.
func Migrate() error {
	ctx := context.Background()

	stmts := []string{
		// Extension for gen_random_uuid()
		`CREATE EXTENSION IF NOT EXISTS pgcrypto`,

		// 1) Base tables in correct order
		// Categories must be first because tasks.category_id references it
		`CREATE TABLE IF NOT EXISTS categories (
			id UUID PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			color VARCHAR(16) NOT NULL DEFAULT '#9e9e9e',
			is_default BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		// Tasks table with all required columns
		`CREATE TABLE IF NOT EXISTS tasks (
			id UUID PRIMARY KEY,
			parent_id UUID NULL REFERENCES tasks(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			priority VARCHAR(20) DEFAULT 'medium',
			category VARCHAR(50),
			category_id UUID NULL REFERENCES categories(id) ON DELETE SET NULL,
			is_completed BOOLEAN NOT NULL DEFAULT FALSE,
			is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
			is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
			deadline TIMESTAMPTZ NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		// Attachments referencing tasks
		`CREATE TABLE IF NOT EXISTS attachments (
			id UUID PRIMARY KEY,
			task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			file_name TEXT NOT NULL,
			file_path TEXT NOT NULL,
			file_size BIGINT NOT NULL,
			uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		// 2) Backward-compatible ALTERs for installations that already have tasks
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN NOT NULL DEFAULT FALSE`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS deadline TIMESTAMPTZ NULL`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS category_id UUID NULL REFERENCES categories(id) ON DELETE SET NULL`,

		// 3) Helpful indexes
		`CREATE INDEX IF NOT EXISTS idx_tasks_parent_id ON tasks(parent_id)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_updated_at ON tasks(updated_at)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_is_deleted ON tasks(is_deleted)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_is_pinned ON tasks(is_pinned)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_deadline ON tasks(deadline)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name ON categories(name)`,
		`CREATE INDEX IF NOT EXISTS idx_attachments_task_id ON attachments(task_id)`,
	}

	for _, s := range stmts {
		if _, err := DB.Exec(ctx, s); err != nil {
			log.Printf("migration statement failed: %s\nerr: %v", s, err)
			return err
		}
	}

	// 4) Seed default category
	_, err := DB.Exec(ctx, `INSERT INTO categories (id, name, color, is_default)
		VALUES (gen_random_uuid(), 'Uncategorized', '#9e9e9e', TRUE)
		ON CONFLICT (name) DO NOTHING`)
	return err
}
