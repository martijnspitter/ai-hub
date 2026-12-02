-- +goose Up
-- One person, many logins (#17): every (provider, subject) a person signs in with, projected from user.joined and
-- user.login_linked. It replaces users.provider/subject, which could hold only one.
CREATE TABLE login_identities (
    provider   text        NOT NULL,                -- login provider id, e.g. dev, google
    subject    text        NOT NULL,                -- the provider's stable user id
    user_id    text        NOT NULL REFERENCES users (id),
    email      text        NOT NULL,                -- the verified email the provider vouched for
    created_at timestamptz NOT NULL,
    PRIMARY KEY (provider, subject)
);
CREATE INDEX login_identities_user ON login_identities (user_id);
INSERT INTO login_identities (provider, subject, user_id, email, created_at)
SELECT provider, subject, id, email, created_at FROM users;
ALTER TABLE users DROP COLUMN provider, DROP COLUMN subject;

-- Sign-ins in progress are operational state, like api_tokens: they live outside the event log.
-- A web sign-in (authorization code + PKCE) waiting for the browser to come back from the provider.
CREATE TABLE web_logins (
    state         text        PRIMARY KEY,          -- the OAuth state, also in the browser's hub_login_state cookie
    provider      text        NOT NULL,
    nonce         text        NOT NULL,             -- must come back in the ID token
    code_verifier text        NOT NULL,             -- PKCE; only ever sent to the provider's token endpoint
    redirect_uri  text        NOT NULL,             -- the code exchange must repeat it
    expires_at    timestamptz NOT NULL
);

-- A device sign-in (`hub login`, RFC 8628) brokered by the hub: the CLI holds device_code, the hub the provider's.
CREATE TABLE device_logins (
    code_hash            text        PRIMARY KEY,   -- sha256 of the device_code handed to the CLI
    provider             text        NOT NULL,
    provider_device_code text        NOT NULL,
    token_name           text        NOT NULL,      -- name of the API token issued on approval
    poll_interval        integer     NOT NULL,      -- seconds between polls; grows on slow_down
    next_poll_at         timestamptz NOT NULL,
    expires_at           timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_logins;
DROP TABLE web_logins;
ALTER TABLE users ADD COLUMN provider text NOT NULL DEFAULT '', ADD COLUMN subject text NOT NULL DEFAULT '';
UPDATE users SET provider = first.provider, subject = first.subject
FROM (SELECT DISTINCT ON (user_id) user_id, provider, subject FROM login_identities ORDER BY user_id, created_at) AS first
WHERE first.user_id = users.id;
ALTER TABLE users ALTER COLUMN provider DROP DEFAULT, ALTER COLUMN subject DROP DEFAULT, ADD UNIQUE (provider, subject);
DROP TABLE login_identities;
