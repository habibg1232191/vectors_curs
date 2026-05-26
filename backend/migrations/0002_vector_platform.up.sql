-- Extend users
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS last_login TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

-- Disciplines: optional description
ALTER TABLE disciplines
    ADD COLUMN IF NOT EXISTS description TEXT;

-- Tests: course dates and creator
ALTER TABLE tests
    ADD COLUMN IF NOT EXISTS discipline_id UUID REFERENCES disciplines(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS start_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS end_date TIMESTAMPTZ;

-- Vector exercises bank
CREATE TABLE IF NOT EXISTS vector_exercises (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    ax DOUBLE PRECISION NOT NULL,
    ay DOUBLE PRECISION NOT NULL,
    az DOUBLE PRECISION NOT NULL,
    bx DOUBLE PRECISION NOT NULL,
    by DOUBLE PRECISION NOT NULL,
    bz DOUBLE PRECISION NOT NULL,
    operation VARCHAR(32) NOT NULL CHECK (operation IN (
        'addition', 'subtraction', 'scalar_product', 'cross_product',
        'angle', 'mixed_product', 'coplanarity'
    )),
    answer_scalar DOUBLE PRECISION,
    answer_x DOUBLE PRECISION,
    answer_y DOUBLE PRECISION,
    answer_z DOUBLE PRECISION,
    difficulty VARCHAR(16) NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vector_exercises_created_by ON vector_exercises(created_by);

-- Link tests to exercises (replaces simplistic questions for vector flow)
CREATE TABLE IF NOT EXISTS test_exercises (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    test_id UUID NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
    exercise_id UUID NOT NULL REFERENCES vector_exercises(id) ON DELETE CASCADE,
    points INT NOT NULL DEFAULT 1,
    sort_order INT NOT NULL DEFAULT 0,
    UNIQUE (test_id, exercise_id)
);

-- Student test attempts with progress
CREATE TABLE IF NOT EXISTS test_attempts (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    test_id UUID NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
    score INT NOT NULL DEFAULT 0,
    max_score INT NOT NULL DEFAULT 0,
    current_index INT NOT NULL DEFAULT 0,
    status VARCHAR(16) NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'completed')),
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    time_spent_sec INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_test_attempts_user ON test_attempts(user_id);

CREATE TABLE IF NOT EXISTS attempt_answers (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    attempt_id UUID NOT NULL REFERENCES test_attempts(id) ON DELETE CASCADE,
    exercise_id UUID NOT NULL REFERENCES vector_exercises(id) ON DELETE CASCADE,
    is_correct BOOLEAN NOT NULL DEFAULT FALSE,
    user_scalar DOUBLE PRECISION,
    user_x DOUBLE PRECISION,
    user_y DOUBLE PRECISION,
    user_z DOUBLE PRECISION,
    answered_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Theory materials
CREATE TABLE IF NOT EXISTS theory_materials (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    keywords TEXT NOT NULL DEFAULT '',
    discipline_id UUID REFERENCES disciplines(id) ON DELETE SET NULL,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_theory_keywords ON theory_materials USING gin (to_tsvector('russian', coalesce(title, '') || ' ' || coalesce(keywords, '') || ' ' || coalesce(content, '')));

-- Bookmarks (student favorites)
CREATE TABLE IF NOT EXISTS theory_bookmarks (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    theory_id UUID NOT NULL REFERENCES theory_materials(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, theory_id)
);

-- Audit log
CREATE TABLE IF NOT EXISTS action_logs (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    details TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_action_logs_created_at ON action_logs(created_at DESC);
