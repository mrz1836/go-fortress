-- Released in v0.1.0: the widgets table, with rows, so the upgrade run applies the next
-- migration to a database that already holds data.
CREATE TABLE widgets (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO widgets (name) VALUES ('sprocket'), ('flange');
