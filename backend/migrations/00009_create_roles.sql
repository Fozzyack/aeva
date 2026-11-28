-- +goose Up
CREATE TABLE roles (
    name TEXT PRIMARY KEY CHECK (name ~ '^[a-z][a-z0-9_]*$')
);

INSERT INTO roles (name) VALUES ('member');

-- Existing and new accounts start with the member role.
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'member' REFERENCES roles(name);
CREATE INDEX users_role_idx ON users (role);

-- +goose Down
ALTER TABLE users DROP COLUMN role;
DROP TABLE roles;
