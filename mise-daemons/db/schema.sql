-- デーモンの init から毎回実行されるため冪等に書く
SET client_min_messages = warning;

CREATE TABLE IF NOT EXISTS counter (
  id int PRIMARY KEY,
  n  bigint NOT NULL
);

INSERT INTO counter (id, n) VALUES (1, 0) ON CONFLICT (id) DO NOTHING;
