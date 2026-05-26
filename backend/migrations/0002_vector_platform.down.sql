DROP TABLE IF EXISTS action_logs;
DROP TABLE IF EXISTS theory_bookmarks;
DROP TABLE IF EXISTS theory_materials;
DROP TABLE IF EXISTS attempt_answers;
DROP TABLE IF EXISTS test_attempts;
DROP TABLE IF EXISTS test_exercises;
DROP TABLE IF EXISTS vector_exercises;

ALTER TABLE tests
    DROP COLUMN IF EXISTS discipline_id,
    DROP COLUMN IF EXISTS created_by,
    DROP COLUMN IF EXISTS start_date,
    DROP COLUMN IF EXISTS end_date;

ALTER TABLE disciplines DROP COLUMN IF EXISTS description;

ALTER TABLE users
    DROP COLUMN IF EXISTS last_login,
    DROP COLUMN IF EXISTS is_active;
