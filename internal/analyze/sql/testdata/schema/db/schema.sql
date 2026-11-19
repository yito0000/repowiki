CREATE TABLE accounts (
  id serial PRIMARY KEY,
  owner text NOT NULL
);
COMMENT ON TABLE accounts IS '口座';
