CREATE TABLE IF NOT EXISTS owner (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    password_hash TEXT NOT NULL CHECK (length(trim(password_hash)) > 0)
) STRICT;

-- SQLite's default trim removes only ASCII spaces. Include Unicode White_Space
-- to match strings.TrimSpace in the API without changing stored Markdown.
-- migrate.go adds the metadata columns (slug, summary, tags, dates).
CREATE TABLE IF NOT EXISTS article (
    id INTEGER PRIMARY KEY,
    owner_id INTEGER NOT NULL REFERENCES owner(id) ON DELETE RESTRICT,
    title TEXT NOT NULL CHECK (length(trim(title,
        char(9,10,11,12,13,32,133,160,5760,8192,8193,8194,8195,8196,8197,
             8198,8199,8200,8201,8202,8232,8233,8239,8287,12288))) BETWEEN 1 AND 200),
    body_md TEXT NOT NULL CHECK (trim(body_md,
        char(9,10,11,12,13,32,133,160,5760,8192,8193,8194,8195,8196,8197,
             8198,8199,8200,8201,8202,8232,8233,8239,8287,12288)) <> ''),
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','publish'))
) STRICT;

CREATE TABLE IF NOT EXISTS article_cover (
    article_id INTEGER PRIMARY KEY REFERENCES article(id) ON DELETE CASCADE,
    mime TEXT NOT NULL CHECK (mime IN ('image/jpeg', 'image/png', 'image/webp')),
    image BLOB NOT NULL CHECK (length(image) BETWEEN 1 AND 2097152)
) STRICT;

CREATE TABLE IF NOT EXISTS deleted_article (
    id INTEGER PRIMARY KEY
) STRICT;
