-- Migration: Add is_all_day and is_completed to time_blocks table
ALTER TABLE time_blocks ADD COLUMN IF NOT EXISTS is_all_day BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE time_blocks ADD COLUMN IF NOT EXISTS is_completed BOOLEAN NOT NULL DEFAULT FALSE;
