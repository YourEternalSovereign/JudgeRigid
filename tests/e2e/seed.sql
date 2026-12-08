\set ON_ERROR_STOP on
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO users (username, email, password_hash, role, email_verified_at)
VALUES ('Reviewer', 'reviewer@example.test', crypt('judge-fixture-password', gen_salt('bf', 10)), 'student', now())
RETURNING id AS reviewer_id \gset
INSERT INTO staff_certificates (fingerprint, user_id) VALUES (decode(:'fingerprint', 'hex'), :reviewer_id);
INSERT INTO academic_groups (course, name, reviewer_id) VALUES (1, 'E2E-1', :reviewer_id);
INSERT INTO users (username, email, password_hash, email_verified_at)
VALUES ('OtherReviewer', 'other-reviewer@example.test', 'fixture', now()) RETURNING id AS other_reviewer_id \gset
INSERT INTO academic_groups (course, name, reviewer_id) VALUES (1, 'E2E-2', :other_reviewer_id);
INSERT INTO users (username, email, password_hash, email_verified_at)
VALUES ('MemberFixture', 'member@example.test', 'fixture', now());
INSERT INTO topics (slug, title) VALUES ('verification', 'Проверка проекта') RETURNING id AS topic_id \gset
INSERT INTO tasks (topic_id, slug) VALUES (:topic_id, 'e2e-echo') RETURNING id AS task_id \gset
INSERT INTO task_versions (task_id, version, title, statement, checker_kind, time_limit_ms, memory_limit_bytes,
                           output_limit_bytes, published_at, submission_kind)
VALUES (:task_id, 1, 'Проверочная задача', 'Выведите полученную строку.', 'alic_iotest_v1', 5000,
        67108864, 2048, now(), 'program') RETURNING id AS version_id \gset
UPDATE tasks SET published_version_id = :version_id WHERE id = :task_id;
INSERT INTO task_examples VALUES (:version_id, 1, 'hello', 'hello');
INSERT INTO test_cases (task_version_id, position, input, expected_outputs)
VALUES (:version_id, 1, 'hello', ARRAY['hello'::bytea]), (:version_id, 2, 'private fixture text', ARRAY['private fixture text'::bytea]);

INSERT INTO tasks (topic_id, slug) VALUES (:topic_id, 'e2e-long') RETURNING id AS long_task_id \gset
INSERT INTO task_versions (task_id, version, title, statement, checker_kind, time_limit_ms,
                           memory_limit_bytes, output_limit_bytes, published_at, submission_kind)
VALUES (:long_task_id, 1, 'Задача с серией тестов', 'Выведите полученную строку.', 'alic_iotest_v1',
        5000, 67108864, 2048, now(), 'program') RETURNING id AS long_version_id \gset
UPDATE tasks SET published_version_id = :long_version_id WHERE id = :long_task_id;
INSERT INTO test_cases (task_version_id, position, input, expected_outputs)
SELECT :long_version_id, n, 'hello', ARRAY['hello'::bytea] FROM generate_series(1, 6) n;
