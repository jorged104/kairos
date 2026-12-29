-- +goose Up
-- Spec 026: personas que ven un objetivo sin gestionarlo. Solo aditiva: la
-- versión anterior de la API no lee esta tabla.
CREATE TABLE objective_observers (
    objective_id uuid        NOT NULL REFERENCES objectives (id) ON DELETE CASCADE,
    user_id      uuid        NOT NULL REFERENCES users (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (objective_id, user_id)
);
CREATE INDEX objective_observers_user_id_idx ON objective_observers (user_id);
CREATE INDEX objectives_owner_id_idx ON objectives (owner_id);

-- +goose Down
DROP INDEX objectives_owner_id_idx;
DROP TABLE objective_observers;
