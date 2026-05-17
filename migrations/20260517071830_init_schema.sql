-- +goose Up
-- +goose StatementBegin
create table users (
  id serial primary key,
  name varchar(50),
  email varchar(100) unique
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table users;
-- +goose StatementEnd
