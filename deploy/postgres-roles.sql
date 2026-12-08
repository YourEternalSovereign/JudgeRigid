\set ON_ERROR_STOP on
\getenv api_password JUDGE_API_DB_PASSWORD
\getenv relay_password JUDGE_RELAY_DB_PASSWORD
\getenv worker_password JUDGE_WORKER_DB_PASSWORD
\getenv maintenance_password JUDGE_MAINTENANCE_DB_PASSWORD
BEGIN;
SELECT format('CREATE ROLE %I', role_name)
FROM unnest(ARRAY['judge_api', 'judge_relay', 'judge_worker', 'judge_maintenance']) AS role_name
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = role_name)
\gexec
ALTER ROLE judge_api LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'api_password';
ALTER ROLE judge_relay LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'relay_password';
ALTER ROLE judge_worker LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'worker_password';
ALTER ROLE judge_maintenance LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'maintenance_password';
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO judge_api, judge_relay, judge_worker, judge_maintenance;

GRANT SELECT ON users, user_sessions, pending_registrations, password_reset_challenges,
    academic_groups, staff_certificates, user_profiles, task_bookmarks, topics, tasks,
    task_versions, task_examples, test_cases, execution_profiles, submissions,
    submission_requests, submission_attempts, submission_test_results, audit_log,
    judge_worker_heartbeats TO judge_api;
GRANT INSERT ON users, user_sessions, pending_registrations, password_reset_challenges,
    academic_groups, staff_certificates, user_profiles, task_bookmarks, topics, tasks,
    task_versions, task_examples, test_cases, submissions, submission_requests, audit_log TO judge_api;
GRANT UPDATE ON users, user_sessions, pending_registrations, password_reset_challenges,
    academic_groups, staff_certificates, user_profiles, topics, tasks TO judge_api;
GRANT UPDATE (status, finished_at) ON submissions, submission_attempts TO judge_api;
GRANT DELETE ON pending_registrations, password_reset_challenges, task_bookmarks, submission_requests TO judge_api;
GRANT SELECT (submission_id, event_type, published_at), INSERT (submission_id, event_type, payload)
    ON outbox_events TO judge_api;

GRANT SELECT ON outbox_events TO judge_relay;
GRANT SELECT (id, status, dispatched_at) ON submissions TO judge_relay;
GRANT UPDATE (published_at) ON outbox_events TO judge_relay;

GRANT SELECT ON submissions, submission_attempts, task_versions, test_cases, execution_profiles, judge_worker_heartbeats TO judge_worker;
GRANT SELECT (id, submission_id, event_type, schema_version) ON outbox_events TO judge_worker;
GRANT UPDATE (dispatched_at, status, current_attempt_id, available_at, finished_at, verdict)
    ON submissions TO judge_worker;
GRANT UPDATE ON submission_attempts, judge_worker_heartbeats TO judge_worker;
GRANT INSERT ON submission_attempts, submission_test_results, processed_events, rejected_submission_events,
    judge_worker_heartbeats TO judge_worker;
GRANT DELETE ON judge_worker_heartbeats TO judge_worker;

GRANT SELECT (id, user_id, created_at, status), UPDATE (status), DELETE ON submissions TO judge_maintenance;
GRANT SELECT (user_id, submission_id, expires_at) ON submission_requests TO judge_maintenance;
GRANT EXECUTE ON FUNCTION prune_submissions(boolean, integer) TO judge_maintenance;
COMMIT;
