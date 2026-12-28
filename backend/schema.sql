CREATE TABLE IF NOT EXISTS owner (
    id smallint PRIMARY KEY CHECK (id = 1),
    password_hash text NOT NULL CHECK (btrim(password_hash) <> '')
);

-- btrim removes only spaces by default. The list below is Unicode White_Space,
-- to match strings.TrimSpace in the API without changing stored Markdown.
-- An identity column never reuses the ID of a deleted article.
CREATE TABLE IF NOT EXISTS article (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id smallint NOT NULL REFERENCES owner(id) ON DELETE RESTRICT,
    title text NOT NULL CHECK (char_length(btrim(title,
        E'\t\n\u000B\f\r \u0085\u00A0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200A\u2028\u2029\u202F\u205F\u3000')) BETWEEN 1 AND 200),
    body_md text NOT NULL CHECK (btrim(body_md,
        E'\t\n\u000B\f\r \u0085\u00A0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200A\u2028\u2029\u202F\u205F\u3000') <> ''),
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'publish')),
    slug text NOT NULL UNIQUE CHECK (char_length(slug) BETWEEN 1 AND 110),
    summary text NOT NULL DEFAULT '' CHECK (char_length(summary) <= 300),
    tags jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(tags) = 'array'),
    published_at date,
    updated_at timestamptz NOT NULL DEFAULT now(),
    reading_minutes integer NOT NULL DEFAULT 1 CHECK (reading_minutes > 0)
);

-- Tokens for AI assistants. A revoked token stays to name the author of its articles.
CREATE TABLE IF NOT EXISTS api_token (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at timestamptz
);

-- Added after the first PostgreSQL release. Empty for articles by the owner.
ALTER TABLE article ADD COLUMN IF NOT EXISTS token_id bigint REFERENCES api_token(id) ON DELETE RESTRICT;

CREATE TABLE IF NOT EXISTS article_cover (
    article_id bigint PRIMARY KEY REFERENCES article(id) ON DELETE CASCADE,
    mime text NOT NULL CHECK (mime IN ('image/jpeg', 'image/png', 'image/webp')),
    image bytea NOT NULL CHECK (octet_length(image) BETWEEN 1 AND 2097152)
);
