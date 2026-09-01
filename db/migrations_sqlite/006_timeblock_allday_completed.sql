-- SQLite Migration: Add is_all_day and is_completed to time_blocks table
ALTER TABLE time_blocks ADD COLUMN is_all_day INTEGER NOT NULL DEFAULT 0;
ALTER TABLE time_blocks ADD COLUMN is_completed INTEGER NOT NULL DEFAULT 0;
