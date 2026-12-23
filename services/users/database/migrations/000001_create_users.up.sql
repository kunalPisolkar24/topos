CREATE TABLE IF NOT EXISTS users (
    id                 uuid PRIMARY KEY,
    email              text NOT NULL CHECK (email = lower(email)),
    username           text NOT NULL,
    name               text,
    first_name         text,
    last_name          text,
    avatar_url         text,
    bio                text,
    banner_url         text,
    email_verified_at  timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_username_key UNIQUE (username),
    CONSTRAINT users_username_format_check CHECK (username ~ '^[a-z0-9_]{3,30}$'),
    CONSTRAINT users_bio_length_check CHECK (bio IS NULL OR char_length(bio) <= 280),
    CONSTRAINT users_avatar_url_check CHECK (
        avatar_url IS NULL
        OR (char_length(avatar_url) <= 2048 AND avatar_url ~ '^https?://')
    ),
    CONSTRAINT users_banner_url_check CHECK (
        banner_url IS NULL
        OR (char_length(banner_url) <= 2048 AND banner_url ~ '^https?://')
    )
);

CREATE OR REPLACE FUNCTION users_create(
    p_id uuid,
    p_email text,
    p_username text,
    p_first_name text,
    p_last_name text,
    p_name text,
    p_avatar_url text,
    p_bio text,
    p_banner_url text
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO users (id, email, username, first_name, last_name, name, avatar_url, bio, banner_url)
    VALUES (p_id, lower(p_email), p_username, p_first_name, p_last_name, p_name, p_avatar_url, p_bio, p_banner_url);
$$;

CREATE OR REPLACE FUNCTION users_get_by_id(p_id uuid)
RETURNS TABLE (
    id uuid,
    email text,
    username text,
    name text,
    first_name text,
    last_name text,
    avatar_url text,
    bio text,
    banner_url text,
    email_verified_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT u.id, u.email, u.username, u.name, u.first_name, u.last_name,
           u.avatar_url, u.bio, u.banner_url,
           u.email_verified_at, u.created_at, u.updated_at
    FROM users u
    WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION users_get_by_email(p_email text)
RETURNS TABLE (
    id uuid,
    email text,
    username text,
    name text,
    first_name text,
    last_name text,
    avatar_url text,
    bio text,
    banner_url text,
    email_verified_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT u.id, u.email, u.username, u.name, u.first_name, u.last_name,
           u.avatar_url, u.bio, u.banner_url,
           u.email_verified_at, u.created_at, u.updated_at
    FROM users u
    WHERE u.email = lower(p_email);
$$;

CREATE OR REPLACE FUNCTION users_get_by_username(p_username text)
RETURNS TABLE (
    id uuid,
    email text,
    username text,
    name text,
    first_name text,
    last_name text,
    avatar_url text,
    bio text,
    banner_url text,
    email_verified_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT u.id, u.email, u.username, u.name, u.first_name, u.last_name,
           u.avatar_url, u.bio, u.banner_url,
           u.email_verified_at, u.created_at, u.updated_at
    FROM users u
    WHERE u.username = p_username;
$$;

CREATE OR REPLACE FUNCTION users_update_profile(
    p_id uuid,
    p_username text,
    p_name text,
    p_first_name text,
    p_last_name text,
    p_avatar_url text,
    p_bio text,
    p_banner_url text
) RETURNS void LANGUAGE sql AS $$
    UPDATE users u
    SET username = coalesce(NULLIF(p_username, ''), u.username),
        name = coalesce(NULLIF(p_name, ''), u.name),
        first_name = coalesce(NULLIF(p_first_name, ''), u.first_name),
        last_name = coalesce(NULLIF(p_last_name, ''), u.last_name),
        avatar_url = coalesce(NULLIF(p_avatar_url, ''), u.avatar_url),
        bio = coalesce(NULLIF(p_bio, ''), u.bio),
        banner_url = coalesce(NULLIF(p_banner_url, ''), u.banner_url),
        updated_at = now()
    WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION users_set_email_verified(p_id uuid, p_verified_at timestamptz)
RETURNS void LANGUAGE sql AS $$
    UPDATE users u
    SET email_verified_at = p_verified_at, updated_at = now()
    WHERE u.id = p_id;
$$;
