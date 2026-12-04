-- +goose Up
-- Onboarding checklist read model (#260), projected from existing events plus onboarding.dismissed (Reset empties it).
-- One row per person. Facts are "when did it first happen"; NULL = not yet. No foreign keys: other modules' read models.
CREATE TABLE onboarding_progress (
    user_id          text        PRIMARY KEY,
    admin            boolean     NOT NULL,
    joined_at        timestamptz NOT NULL,             -- user.joined: the person signed in for the first time
    agent_id         text        NOT NULL DEFAULT '',  -- their personal agent (agent.registered)
    agent_space_id   text        NOT NULL DEFAULT '',  -- the direct conversation with it (direct_conversation.created)
    runner_at        timestamptz,                      -- runner.registered for their agent
    first_message_at timestamptz,                      -- first message by the person in that conversation
    first_answer_at  timestamptz,                      -- first message by the agent in it, after the person's
    profile_at       timestamptz,                      -- agent.profile_updated for their agent
    channel_at       timestamptz,                      -- first member.joined by the person
    dismissed_at     timestamptz                       -- onboarding.dismissed
);
CREATE INDEX onboarding_progress_agent ON onboarding_progress (agent_id) WHERE agent_id <> '';
CREATE INDEX onboarding_progress_space ON onboarding_progress (agent_space_id) WHERE agent_space_id <> '';

-- +goose Down
DROP TABLE onboarding_progress;
