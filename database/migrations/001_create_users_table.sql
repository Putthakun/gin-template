-- Migration: 001_create_users_table
-- Note: This project uses GORM AutoMigrate for development convenience.
-- For production, use a proper migration tool (goose, atlas, migrate).
-- This file serves as documentation of the expected schema.

CREATE TABLE IF NOT EXISTS users (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(100)  NOT NULL,
    email       VARCHAR(255)  NOT NULL,
    password    VARCHAR(255)  NOT NULL,
    role        VARCHAR(50)   NOT NULL DEFAULT 'user',
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ   -- soft delete (NULL = active)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email     ON users (email) WHERE deleted_at IS NULL;
CREATE        INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);
