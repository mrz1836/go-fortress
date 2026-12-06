-- Added after v0.1.0: a required column, filled in for the existing rows by its default.
ALTER TABLE widgets ADD COLUMN color text NOT NULL DEFAULT 'gray';
