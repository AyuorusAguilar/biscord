-- name: ResetDBUsers :exec
DELETE FROM users;
-- name: ResetDBChannels :exec
DELETE FROM channels;
-- name: ResetDBMessages :exec
DELETE FROM messages;