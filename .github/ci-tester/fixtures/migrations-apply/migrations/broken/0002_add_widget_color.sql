-- Added after v0.1.0, with a typo: DEFALT is not a keyword, so PostgreSQL rejects the
-- statement with a syntax error and the apply check must fail.
ALTER TABLE widgets ADD COLUMN color text NOT NULL DEFALT 'gray';
