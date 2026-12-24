-- +goose Up
CREATE INDEX link_last_seen_idx
    ON link (last_seen);

-- +goose Down
DROP INDEX link_last_seen_idx;
