-- +goose Up
create table password_reset_challenges (
    challenge_hash bytea primary key,
    user_id bigint not null references users(id) on delete cascade,
    code_hash bytea not null,
    expires_at timestamptz not null,
    failed_attempts smallint not null default 0 check (failed_attempts between 0 and 5)
);
create index password_reset_expiry_idx on password_reset_challenges(expires_at);
create index password_reset_user_idx on password_reset_challenges(user_id);
create index audit_log_recent_idx on audit_log (id desc);

-- +goose Down
drop index audit_log_recent_idx;
drop table password_reset_challenges;
