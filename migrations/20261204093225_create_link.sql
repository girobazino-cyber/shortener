-- +goose Up
CREATE TABLE link (code TEXT PRIMARY KEY,
                    url TEXT  NOT NULL ,
                    visits INT NOT NULL,
                    created_at TIMESTAMPTZ NOT NULL ,
                    last_seen TIMESTAMPTZ NOT NULL);
-- +goose Down
DROP TABLE link;