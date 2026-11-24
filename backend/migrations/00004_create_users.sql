-- +goose Up
CREATE TABLE branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (name ~ '[^[:space:]]')
);

-- Account creation and the seed CLI do not yet take a branch argument.
INSERT INTO branches (id, name) VALUES ('3d364d9b-2c56-4106-adc8-0a301f8172a9', 'Unassigned');

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    branch_id UUID NOT NULL DEFAULT '3d364d9b-2c56-4106-adc8-0a301f8172a9' REFERENCES branches(id),
    name TEXT NOT NULL CHECK (name ~ '[^[:space:]]'),
    email TEXT NOT NULL CHECK (length(btrim(email)) > 0 AND email = btrim(email)),
    password_hash TEXT NOT NULL CHECK (length(password_hash) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_unique ON users (lower(email));
CREATE INDEX users_branch_id_idx ON users (branch_id);

-- +goose Down
DROP TABLE users;
DROP TABLE branches;
