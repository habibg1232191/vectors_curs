-- Demo password for all accounts: password123
INSERT INTO users (id, name, email, password) VALUES
    ('11111111-1111-1111-1111-111111111101', 'Администратор', 'admin@example.com', '$2a$10$tvBB2FUPEKovrwcWfWoNHuNTsT8R9GbYipFHYZ7w9z2P.gkOJ7p9a'),
    ('11111111-1111-1111-1111-111111111102', 'Преподаватель Иванов', 'teacher@example.com', '$2a$10$tvBB2FUPEKovrwcWfWoNHuNTsT8R9GbYipFHYZ7w9z2P.gkOJ7p9a'),
    ('11111111-1111-1111-1111-111111111103', 'Студент Петров', 'student@example.com', '$2a$10$tvBB2FUPEKovrwcWfWoNHuNTsT8R9GbYipFHYZ7w9z2P.gkOJ7p9a')
ON CONFLICT (email) DO NOTHING;

INSERT INTO roles (kind, user_id)
SELECT 'admin', '11111111-1111-1111-1111-111111111101'
WHERE NOT EXISTS (SELECT 1 FROM roles WHERE user_id = '11111111-1111-1111-1111-111111111101' AND kind = 'admin');

INSERT INTO roles (kind, user_id)
SELECT 'teacher', '11111111-1111-1111-1111-111111111102'
WHERE NOT EXISTS (SELECT 1 FROM roles WHERE user_id = '11111111-1111-1111-1111-111111111102' AND kind = 'teacher');

INSERT INTO roles (kind, user_id)
SELECT 'student', '11111111-1111-1111-1111-111111111103'
WHERE NOT EXISTS (SELECT 1 FROM roles WHERE user_id = '11111111-1111-1111-1111-111111111103' AND kind = 'student');

INSERT INTO disciplines (id, name, description)
SELECT '22222222-2222-2222-2222-222222222201', 'Линейная алгебра', 'Модуль «Векторы в пространстве»'
WHERE NOT EXISTS (SELECT 1 FROM disciplines WHERE id = '22222222-2222-2222-2222-222222222201');

INSERT INTO groups (id, name, curator_id, discipline_id)
SELECT '33333333-3333-3333-3333-333333333301', 'ДИНРб-21', '11111111-1111-1111-1111-111111111102', '22222222-2222-2222-2222-222222222201'
WHERE NOT EXISTS (SELECT 1 FROM groups WHERE id = '33333333-3333-3333-3333-333333333301');

UPDATE users SET group_id = '33333333-3333-3333-3333-333333333301'
WHERE id = '11111111-1111-1111-1111-111111111103';

INSERT INTO vector_exercises (id, ax, ay, az, bx, by, bz, operation, answer_scalar, answer_x, answer_y, answer_z, difficulty, created_by)
SELECT '44444444-4444-4444-4444-444444444401', 1, 2, 3, 4, 5, 6, 'scalar_product', 32, NULL, NULL, NULL, 'medium', '11111111-1111-1111-1111-111111111102'
WHERE NOT EXISTS (SELECT 1 FROM vector_exercises WHERE id = '44444444-4444-4444-4444-444444444401');

INSERT INTO tests (id, group_id, name, description, count, discipline_id, created_by, start_date, end_date)
SELECT '55555555-5555-5555-5555-555555555501', '33333333-3333-3333-3333-333333333301',
       'Тест: векторные операции', 'Демонстрационный тест', 1,
       '22222222-2222-2222-2222-222222222201', '11111111-1111-1111-1111-111111111102',
       NOW() - INTERVAL '1 day', NOW() + INTERVAL '365 days'
WHERE NOT EXISTS (SELECT 1 FROM tests WHERE id = '55555555-5555-5555-5555-555555555501');

INSERT INTO test_exercises (test_id, exercise_id, points, sort_order)
SELECT '55555555-5555-5555-5555-555555555501', '44444444-4444-4444-4444-444444444401', 1, 0
WHERE NOT EXISTS (
    SELECT 1 FROM test_exercises
    WHERE test_id = '55555555-5555-5555-5555-555555555501'
      AND exercise_id = '44444444-4444-4444-4444-444444444401'
);

INSERT INTO theory_materials (id, title, content, keywords, discipline_id, created_by)
SELECT '66666666-6666-6666-6666-666666666601', 'Скалярное произведение',
       'Скалярное произведение векторов a и b: a·b = |a||b|cos(α).',
       'скалярное произведение векторы', '22222222-2222-2222-2222-222222222201', '11111111-1111-1111-1111-111111111102'
WHERE NOT EXISTS (SELECT 1 FROM theory_materials WHERE id = '66666666-6666-6666-6666-666666666601');
