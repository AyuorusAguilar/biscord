-- name: AddFriend :one
INSERT INTO friends(
	user1id,
	user2id
) VALUES (
	sqlc.arg(user1id),
	sqlc.arg(user2id)
) RETURNING *;

-- name: DeleteFriend :one
DELETE FROM friends WHERE
	user1id = sqlc.arg(user1id) AND
	user2id = sqlc.arg(user2id)
RETURNING *;

-- name: GetFriends :many
SELECT users.id, users.username, users.profilepic, users.created_at FROM users
	INNER JOIN (SELECT
		CAST(
			CASE
				WHEN user1id = sqlc.arg(userid) THEN user2id
				ELSE user1id
			END AS INTEGER
		) AS friendid
		FROM friends
		WHERE user1id = sqlc.arg(userid) OR user2id = sqlc.arg(userid))
	AS ids
	ON users.id = ids.friendid;

-- name: IsFriend :one
SELECT EXISTS (
	SELECT 1 FROM friends
	WHERE user1id = sqlc.arg(id1) AND user2id = sqlc.arg(id2) 
) as existe; 