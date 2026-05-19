-- +goose Up
-- +goose StatementBegin
create table users_meta (
    id serial primary key,
    user_id bigint references users (id),
    meta varchar(100) unique
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table users_meta;
-- +goose StatementEnd
