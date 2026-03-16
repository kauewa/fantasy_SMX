-- Migration 0004: Rename firebase_uid to supabase_uid
--
-- Removes Firebase dependency from the users table.
-- The column now stores the Supabase Auth user UUID (auth.users.id).

ALTER TABLE users RENAME COLUMN firebase_uid TO supabase_uid;
