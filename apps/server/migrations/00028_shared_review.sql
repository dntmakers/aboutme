-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE resumes ADD COLUMN feedback_enabled boolean;

CREATE TABLE resume_reviews (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    resume_id uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    reviewer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reviewer_name text NOT NULL,
    slug_seen text NOT NULL,
    revision bigint NOT NULL DEFAULT 1,
    seen_revision bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT resume_reviews_resume_reviewer_key UNIQUE (resume_id, reviewer_id),
    CONSTRAINT resume_reviews_name_check CHECK (char_length(reviewer_name) BETWEEN 1 AND 80),
    CONSTRAINT resume_reviews_slug_check CHECK (char_length(slug_seen) BETWEEN 4 AND 30),
    CONSTRAINT resume_reviews_revision_check CHECK (revision >= 1),
    CONSTRAINT resume_reviews_seen_check CHECK (seen_revision BETWEEN 0 AND revision),
    CONSTRAINT resume_reviews_times_check CHECK (updated_at >= created_at)
);

CREATE INDEX resume_reviews_reviewer_created_idx ON resume_reviews (reviewer_id, created_at);
CREATE INDEX resume_reviews_updated_idx ON resume_reviews (updated_at);

CREATE TABLE resume_review_comments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    review_id uuid NOT NULL REFERENCES resume_reviews (id) ON DELETE CASCADE,
    position smallint NOT NULL,
    section_key text,
    section_type text,
    entry_id uuid,
    body text NOT NULL,
    resolved boolean NOT NULL DEFAULT false,
    CONSTRAINT resume_review_comments_position_key UNIQUE (review_id, position),
    CONSTRAINT resume_review_comments_position_check CHECK (position BETWEEN 0 AND 20),
    CONSTRAINT resume_review_comments_section_check CHECK (section_key ~ '^([a-z]{1,36}|[0-9a-f-]{36})$'),
    CONSTRAINT resume_review_comments_type_check CHECK (section_type IN
        ('profile', 'work', 'education', 'skill', 'language', 'certificate', 'project', 'custom')),
    CONSTRAINT resume_review_comments_anchor_check CHECK (
        (section_key IS NULL) = (section_type IS NULL)
        AND (entry_id IS NULL OR section_key IS NOT NULL)
    ),
    CONSTRAINT resume_review_comments_body_check CHECK (
        char_length(body) BETWEEN 1 AND CASE WHEN section_key IS NULL THEN 2000 ELSE 1000 END
    )
);

CREATE UNIQUE INDEX resume_review_comments_overall_idx
    ON resume_review_comments (review_id) WHERE section_key IS NULL;

CREATE TABLE review_blocks (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    owner_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_name text NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT review_blocks_pair_key UNIQUE (owner_id, blocked_id),
    CONSTRAINT review_blocks_pair_check CHECK (owner_id <> blocked_id),
    CONSTRAINT review_blocks_name_check CHECK (char_length(blocked_name) BETWEEN 1 AND 80)
);

CREATE INDEX review_blocks_blocked_idx ON review_blocks (blocked_id);

CREATE TABLE review_removals (
    id uuid PRIMARY KEY,
    resume_id uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    reviewer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reviewer_name text NOT NULL,
    removed_by text NOT NULL,
    created_at timestamptz NOT NULL,
    removed_at timestamptz NOT NULL,
    CONSTRAINT review_removals_name_check CHECK (char_length(reviewer_name) BETWEEN 1 AND 80),
    CONSTRAINT review_removals_by_check CHECK (removed_by IN ('writer', 'owner')),
    CONSTRAINT review_removals_times_check CHECK (removed_at >= created_at)
);

CREATE INDEX review_removals_resume_idx ON review_removals (resume_id, removed_at);
CREATE INDEX review_removals_reviewer_idx ON review_removals (reviewer_id, removed_at);
CREATE INDEX review_removals_removed_idx ON review_removals (removed_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON resume_reviews, resume_review_comments, review_removals TO aboutme_app;
GRANT SELECT, INSERT, DELETE ON review_blocks TO aboutme_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';

DROP TABLE review_removals;
DROP TABLE review_blocks;
DROP TABLE resume_review_comments;
DROP TABLE resume_reviews;
ALTER TABLE resumes DROP COLUMN feedback_enabled;
