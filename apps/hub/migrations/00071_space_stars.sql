-- +goose Up
-- Stars on the hub (#654): one person's own pin of a channel or direct conversation, so it follows them to every browser.
-- Projected from space.star_set (the event's actor is the person); unstarred is no row. Not a foreign key to spaces: a
-- rebuild replays the log into both tables.
CREATE TABLE space_stars (
    actor_id   text        NOT NULL,
    space_id   text        NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (actor_id, space_id)
);

-- +goose Down
DROP TABLE space_stars;
