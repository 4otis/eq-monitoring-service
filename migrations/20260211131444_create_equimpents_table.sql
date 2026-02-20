-- +goose Up
-- +goose StatementBegin
CREATE TABLE equipments(
    id SERIAL PRIMARY KEY,
    n INTEGER NOT NULL,
    mqtt VARCHAR(255) NOT NULL,
    invid VARCHAR(255) NOT NULL,
    unit_guid VARCHAR(255) NOT NULL,
    msg_id VARCHAR(255) NOT NULL,
    text TEXT NOT NULL,
    context TEXT NOT NULL,
    class VARCHAR(10) NOT NULL,
    level INTEGER NOT NULL DEFAULT 100,
    area VARCHAR(10) NOT NULL DEFAULT 'LOCAL',
    addr VARCHAR(255) NOT NULL,
    block VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    bit INTEGER CHECK (bit >= 0) NOT NULL,
    invert_bit BOOLEAN NOT NULL DEFAULT false,
    UNIQUE(unit_guid, msg_id)
);

CREATE INDEX idx_equipments_unit_guid ON equipments(unit_guid);
CREATE INDEX idx_equipments_unit_guid_desc ON equipments(unit_guid DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE equipments;
-- +goose StatementEnd
