-- +goose Up
create table pending_registrations (
    challenge_hash bytea primary key check (octet_length(challenge_hash) = 32),
    username text not null,
    email text not null,
    password_hash text not null,
    code_hash bytea not null check (octet_length(code_hash) = 32),
    failed_attempts smallint not null default 0 check (failed_attempts between 0 and 5),
    code_expires_at timestamptz not null,
    resend_at timestamptz not null,
    expires_at timestamptz not null,
    check (code_expires_at <= expires_at)
);

create index pending_registrations_expiry_idx on pending_registrations (expires_at);

-- +goose Down
drop table pending_registrations;
