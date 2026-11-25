-- +goose Up
CREATE TABLE candidacies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    position_id UUID NOT NULL REFERENCES election_positions(id),
    user_id UUID NOT NULL REFERENCES users(id),
    ballot_name TEXT NOT NULL CHECK (ballot_name ~ '[^[:space:]]'),
    UNIQUE (position_id, user_id)
);

-- +goose Down
DROP TABLE candidacies;
