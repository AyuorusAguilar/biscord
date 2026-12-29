-- name: CreateChannel :one
INSERT INTO channels (
    type, 
    created_at
) VALUES(
    sqlc.arg(chanType),
    DATETIME('now')
) RETURNING id;

-- name: SendMessage :one
INSERT INTO messages (
    senderID,
    channelID,
    content,
    created_at
) VALUES (
    sqlc.arg(senderID),
    sqlc.arg(channelID),
    sqlc.arg(content),
    DATETIME('now')
) RETURNING *;

-- name: GetMessagesFromChannel :many
SELECT messages.id, messages.senderID, messages.content, messages.created_at, COALESCE(users.username, '') as username
    FROM messages 
    LEFT JOIN users on users.id = messages.senderID
    WHERE channelID = sqlc.arg(channelID);

-- name: GetDMChannelsByUser :many
SELECT channelID from dm_channels WHERE user1id = sqlc.arg(userid) OR user2id = sqlc.arg(userid);

-- name: GetGroupChannelsByUser :many
SELECT channelID as id from channelmembers WHERE userID = sqlc.arg(userid);

-- name: GetChannelsUserHasAccessToById :many
SELECT channelID AS ChannelID from dm_channels WHERE user1id = sqlc.arg(userid) OR user2id = sqlc.arg(userid)
UNION
SELECT channelID AS ChannelID from channelmembers WHERE userID = sqlc.arg(userid);

-- name: GetChannelType :one
SELECT type from channels WHERE id = sqlc.arg(channelID);

-- name: GetDMMembers :one
SELECT user1id, user2id FROM dm_channels WHERE channelID = sqlc.arg(id);

-- name: GetDMChannelIdByMembersId :one
SELECT channelID FROM dm_channels WHERE user1ID = sqlc.arg(User1id) AND user2ID = sqlc.arg(user2ID);

-- name: GetDMChannelMembersIdById :one
SELECT user1ID, user2ID FROM dm_channels WHERE channelID = sqlc.arg(channelID);

-- name: CreateDMChannelRegistry :one
INSERT INTO dm_channels (
    channelID,
    user1ID,
    user2ID,
    created_at
) VALUES (
    sqlc.arg(channelID),
    sqlc.arg(user1ID),
    sqlc.arg(user2ID),
    DATETIME('now')
) RETURNING *;