-- +goose Up
CREATE TABLE friends (
  user1id INTEGER NOT NULL,
  user2id INTEGER NOT NULL,
  CONSTRAINT fk_user1id FOREIGN KEY (user1id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_user2id FOREIGN KEY (user2id) REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (user1id, user2id)
);

-- +goose Down
DROP TABLE friends;