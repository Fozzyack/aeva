-- +goose Up
CREATE TABLE elections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    branch_id UUID NOT NULL REFERENCES branches(id),
    name TEXT NOT NULL CHECK (name ~ '[^[:space:]]'),
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT elections_valid_window CHECK (closes_at > opens_at)
);

CREATE INDEX elections_branch_id_idx ON elections (branch_id);

-- +goose Down
DROP TABLE elections;
