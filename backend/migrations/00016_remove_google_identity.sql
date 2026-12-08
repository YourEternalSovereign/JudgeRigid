-- +goose Up
alter table users drop column google_subject;

-- +goose Down
alter table users add column google_subject text unique;
