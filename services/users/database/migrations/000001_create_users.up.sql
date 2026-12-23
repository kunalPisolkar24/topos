CREATE TABLE IF NOT EXISTS users (
    id                 uuid PRIMARY KEY,
    email              text NOT NULL CHECK (email = lower(email)),
    name               text,
    first_name         text,
    last_name          text,
    image              text,
    email_verified_at  timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email)
);

CREATE OR REPLACE FUNCTION users_create(
    p_id uuid,
    p_email text,
    p_first_name text,
    p_last_name text,
    p_name text,
    p_image text
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO users (id, email, first_name, last_name, name, image)
    VALUES (p_id, lower(p_email), p_first_name, p_last_name, p_name, p_image);
$$;

CREATE OR REPLACE FUNCTION users_get_by_id(p_id uuid)
RETURNS TABLE (
    id uuid,
    email text,
    name text,
    first_name text,
    last_name text,
    image text,
    email_verified_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT u.id, u.email, u.name, u.first_name, u.last_name, u.image,
           u.email_verified_at, u.created_at, u.updated_at
    FROM users u
    WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION users_get_by_email(p_email text)
RETURNS TABLE (
    id uuid,
    email text,
    name text,
    first_name text,
    last_name text,
    image text,
    email_verified_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT u.id, u.email, u.name, u.first_name, u.last_name, u.image,
           u.email_verified_at, u.created_at, u.updated_at
    FROM users u
    WHERE u.email = lower(p_email);
$$;

CREATE OR REPLACE FUNCTION users_update_profile(
    p_id uuid,
    p_name text,
    p_first_name text,
    p_last_name text,
    p_image text
) RETURNS void LANGUAGE sql AS $$
    UPDATE users u
    SET name = coalesce(NULLIF(p_name, ''), u.name),
        first_name = coalesce(NULLIF(p_first_name, ''), u.first_name),
        last_name = coalesce(NULLIF(p_last_name, ''), u.last_name),
        image = coalesce(NULLIF(p_image, ''), u.image),
        updated_at = now()
    WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION users_set_email_verified(p_id uuid, p_verified_at timestamptz)
RETURNS void LANGUAGE sql AS $$
    UPDATE users u
    SET email_verified_at = p_verified_at, updated_at = now()
    WHERE u.id = p_id;
$$;
