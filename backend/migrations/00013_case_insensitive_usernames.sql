-- +goose Up
create unique index users_username_folded_key on users (lower(username collate "C"));

-- +goose Down
drop index users_username_folded_key;
