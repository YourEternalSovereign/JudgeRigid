-- +goose Up
alter table submissions add column source_sha256 bytea;

update submissions
set source_sha256 = sha256(convert_to(source_code, 'UTF8'));

alter table submissions
    alter column source_sha256 set not null,
    add constraint submissions_source_sha256_size check (octet_length(source_sha256) = 32);

create index submissions_active_source_idx
    on submissions (user_id, task_version_id, execution_profile_id, source_sha256, created_at, id)
    where status in ('queued', 'running');

-- +goose Down
drop index submissions_active_source_idx;
alter table submissions drop column source_sha256;
