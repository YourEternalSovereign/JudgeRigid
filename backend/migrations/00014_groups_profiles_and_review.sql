-- +goose Up
create table academic_groups (
    id bigint generated always as identity primary key,
    course smallint not null check (course between 1 and 6),
    name text not null check (char_length(name) between 1 and 80),
    reviewer_id bigint not null references users(id),
    unique (course, name)
);
create index academic_groups_reviewer_idx on academic_groups (reviewer_id);
alter table users add column group_id bigint references academic_groups(id);
alter table pending_registrations add column group_id bigint references academic_groups(id);
alter table submissions add column group_id bigint references academic_groups(id);
create index submissions_group_history_idx on submissions (group_id, created_at desc, id desc);
alter table topics add column archived_at timestamptz;

create table user_profiles (
    user_id bigint primary key references users(id) on delete cascade,
    bio text not null default '' check (char_length(bio) <= 300),
    avatar bytea,
    cover bytea
);

create table staff_certificates (
    fingerprint bytea primary key check (octet_length(fingerprint) = 32),
    user_id bigint not null references users(id) on delete cascade,
    revoked_at timestamptz
);

-- +goose Down
drop table staff_certificates;
drop table user_profiles;
alter table topics drop column archived_at;
alter table submissions drop column group_id;
alter table pending_registrations drop column group_id;
alter table users drop column group_id;
drop table academic_groups;
