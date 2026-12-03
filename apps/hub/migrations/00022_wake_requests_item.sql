-- +goose Up
-- Inbox items show their wake decision (#155): the inbox reads wake requests by item.
CREATE INDEX wake_requests_item ON wake_requests (item_id, mode);

-- +goose Down
DROP INDEX wake_requests_item;
