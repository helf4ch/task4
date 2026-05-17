-- +goose Up
-- +goose StatementBegin
insert into users (name, email) values
('alpha', 'alpha@example.com'),
('beta', 'beta@example.com'),
('gamma', 'gamma@example.com'),
('theta', 'theta@example.com');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
truncate table users;
-- +goose StatementEnd
