-- 0094_speaking_episodes: "Daily Speaking" podcast episodes (English course).
-- Each row is one script: written by the AI on request, or pasted by the
-- learner from another AI. The script is kept as-is (Markdown with HOST / A / B
-- speaker labels); the web player parses and reads it line by line, with a
-- Vietnamese voice for HOST and English voices for A and B. pos is the line the
-- learner stopped at, so they can continue later.

CREATE TABLE IF NOT EXISTS speaking_episodes (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    episode    INT  NOT NULL DEFAULT 1,
    title      TEXT NOT NULL DEFAULT '',
    topic      TEXT NOT NULL DEFAULT '',
    script     TEXT NOT NULL,
    source     TEXT NOT NULL DEFAULT 'ai',   -- ai | paste
    pos        INT  NOT NULL DEFAULT 0,
    done       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_speaking_episodes_user ON speaking_episodes (user_id, id DESC);
