-- +goose Up
-- Read models can be rebuilt from the log (`hub admin rebuild`, #96): the rebuild deletes a projection's rows and
-- replays the log into them in one transaction. Tables that are not projected but reference a read model must let
-- that happen, so their foreign keys are checked at commit instead of per statement (the rows come back with the
-- same ids). Every such foreign key must be DEFERRABLE.
ALTER TABLE api_tokens ALTER CONSTRAINT api_tokens_user_id_fkey DEFERRABLE INITIALLY IMMEDIATE;
ALTER TABLE api_tokens ALTER CONSTRAINT api_tokens_agent_id_fkey DEFERRABLE INITIALLY IMMEDIATE;

-- +goose Down
ALTER TABLE api_tokens ALTER CONSTRAINT api_tokens_agent_id_fkey NOT DEFERRABLE;
ALTER TABLE api_tokens ALTER CONSTRAINT api_tokens_user_id_fkey NOT DEFERRABLE;
