-- name: ResetDBUsers :exec
DELETE FROM users;
-- name: ResetDBMessages :exec
DELETE FROM channels;
-- name: ResetDBChannels :exec
DELETE FROM messages;