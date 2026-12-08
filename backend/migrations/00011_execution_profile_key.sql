-- +goose Up
ALTER TABLE execution_profiles ADD COLUMN profile_key text UNIQUE;

WITH existing AS (
    SELECT id FROM execution_profiles
    WHERE language = 'cpp' AND image_digest = 'host:debian-trixie'
      AND compile_args = ARRAY['-std=c++23', '-O2', '-static'] AND runner_version = 'nsjail-3.6-v1'
    ORDER BY id LIMIT 1
), adopted AS (
    UPDATE execution_profiles SET profile_key = 'cpp23-nsjail-v1'
    WHERE id = (SELECT id FROM existing) RETURNING id
)
INSERT INTO execution_profiles (profile_key, language, image_digest, compile_args, runner_version)
SELECT 'cpp23-nsjail-v1', 'cpp', 'host:debian-trixie', ARRAY['-std=c++23', '-O2', '-static'], 'nsjail-3.6-v1'
WHERE NOT EXISTS (SELECT 1 FROM adopted);

-- +goose Down
-- Keep the profile and its ID for existing submissions.
ALTER TABLE execution_profiles DROP COLUMN profile_key;
