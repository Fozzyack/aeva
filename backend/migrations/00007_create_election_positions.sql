-- +goose Up
CREATE TABLE election_positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    election_id UUID NOT NULL REFERENCES elections(id),
    title TEXT NOT NULL CHECK (title ~ '[^[:space:]]'),
    display_order INTEGER NOT NULL DEFAULT 0 CHECK (display_order >= 0),
    UNIQUE (election_id, title)
);

-- +goose Down
DROP TABLE election_positions;
