-- Released in v0.1.0, then edited after the release to add the description column. A fresh
-- database gets the column; a database upgraded from v0.1.0 already recorded this file, so
-- the runner skips it and the column never arrives. The schema comparison must catch that.
CREATE TABLE widgets (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    description text,
    created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO widgets (name) VALUES ('sprocket'), ('flange');
