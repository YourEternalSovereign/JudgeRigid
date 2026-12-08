-- +goose Up
create unique index users_email_folded_key on users (lower(email collate "C"));
alter table users drop constraint users_email_key;
drop index users_username_folded_key;
alter table users drop constraint users_username_key;
alter table users add column google_subject text unique;

-- +goose Down
alter table users add constraint users_username_key unique (username);
create unique index users_username_folded_key on users (lower(username collate "C"));
alter table users add constraint users_email_key unique (email);
drop index users_email_folded_key;
alter table users drop column google_subject;
