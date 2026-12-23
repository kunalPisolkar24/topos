CREATE TABLE IF NOT EXISTS sessions (
    id              uuid PRIMARY KEY,
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at      timestamptz NOT NULL,
    revoked_at      timestamptz,
    ip_address      inet,
    user_agent      text NOT NULL DEFAULT '',
    browser         text NOT NULL DEFAULT '',
    browser_version text NOT NULL DEFAULT '',
    os              text NOT NULL DEFAULT '',
    device_type     text NOT NULL DEFAULT 'unknown' CHECK (device_type IN ('desktop', 'mobile', 'tablet', 'bot', 'unknown')),
    country_code    text NOT NULL DEFAULT '',
    city            text NOT NULL DEFAULT '',
    last_seen_at    timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sessions_active_user_idx
    ON sessions (user_id, last_seen_at DESC) WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS sessions_expired_global_idx
    ON sessions (expires_at) WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS sessions_revoked_global_idx
    ON sessions (revoked_at) WHERE revoked_at IS NOT NULL;

CREATE OR REPLACE FUNCTION sessions_create(
    p_id uuid,
    p_user_id uuid,
    p_expires_at timestamptz,
    p_ip_address inet,
    p_user_agent text,
    p_browser text,
    p_browser_version text,
    p_os text,
    p_device_type text,
    p_country_code text,
    p_city text
) RETURNS void LANGUAGE sql AS $$
    WITH cleaned AS (
        DELETE FROM sessions s
        WHERE s.user_id = p_user_id
          AND (
              s.expires_at <= now()
              OR (s.revoked_at IS NOT NULL AND s.revoked_at < now() - interval '7 days')
          )
        RETURNING s.id
    )
    INSERT INTO sessions (
        id, user_id, expires_at,
        ip_address, user_agent, browser, browser_version, os, device_type,
        country_code, city
    )
    VALUES (
        p_id, p_user_id, p_expires_at,
        p_ip_address, p_user_agent, p_browser, p_browser_version, p_os, p_device_type,
        p_country_code, p_city
    );
$$;

CREATE OR REPLACE FUNCTION register_user(
    p_id uuid,
    p_identity_id uuid,
    p_email text,
    p_username text,
    p_password_hash text,
    p_first_name text,
    p_last_name text,
    p_name text,
    p_avatar_url text,
    p_bio text,
    p_banner_url text,
    p_session_id uuid,
    p_expires_at timestamptz,
    p_ip_address inet,
    p_user_agent text,
    p_browser text,
    p_browser_version text,
    p_os text,
    p_device_type text,
    p_country_code text,
    p_city text
) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    PERFORM users_create(p_id, p_email, p_username, p_first_name, p_last_name, p_name, p_avatar_url, p_bio, p_banner_url);
    PERFORM auth_identities_create(p_identity_id, p_id, 'credential', lower(p_email), p_email, p_password_hash);
    PERFORM sessions_create(
        p_session_id, p_id, p_expires_at,
        p_ip_address, p_user_agent, p_browser, p_browser_version, p_os, p_device_type,
        p_country_code, p_city
    );
END;
$$;

CREATE OR REPLACE FUNCTION register_oauth_user(
    p_id uuid,
    p_identity_id uuid,
    p_email text,
    p_username text,
    p_email_verified_at timestamptz,
    p_first_name text,
    p_last_name text,
    p_name text,
    p_avatar_url text,
    p_bio text,
    p_banner_url text,
    p_provider text,
    p_provider_account_id text,
    p_session_id uuid,
    p_expires_at timestamptz,
    p_ip_address inet,
    p_user_agent text,
    p_browser text,
    p_browser_version text,
    p_os text,
    p_device_type text,
    p_country_code text,
    p_city text
) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    PERFORM users_create(p_id, p_email, p_username, p_first_name, p_last_name, p_name, p_avatar_url, p_bio, p_banner_url);
    IF p_email_verified_at IS NOT NULL THEN
        PERFORM users_set_email_verified(p_id, p_email_verified_at);
    END IF;
    PERFORM auth_identities_create(
        p_identity_id, p_id, p_provider, p_provider_account_id, lower(p_email), ''
    );
    PERFORM sessions_create(
        p_session_id, p_id, p_expires_at,
        p_ip_address, p_user_agent, p_browser, p_browser_version, p_os, p_device_type,
        p_country_code, p_city
    );
END;
$$;

CREATE OR REPLACE FUNCTION sessions_get_by_id(p_id uuid)
RETURNS TABLE (
    id uuid,
    user_id uuid,
    expires_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    ip_address inet,
    user_agent text,
    browser text,
    browser_version text,
    os text,
    device_type text,
    country_code text,
    city text,
    last_seen_at timestamptz
) LANGUAGE sql AS $$
    SELECT s.id, s.user_id, s.expires_at, s.revoked_at, s.created_at,
           s.updated_at, s.ip_address, s.user_agent, s.browser,
           s.browser_version, s.os, s.device_type, s.country_code, s.city, s.last_seen_at
    FROM sessions s
    WHERE s.id = p_id;
$$;

CREATE OR REPLACE FUNCTION sessions_revoke(p_id uuid, p_user_id uuid)
RETURNS void LANGUAGE sql AS $$
    UPDATE sessions s
    SET revoked_at = now(), updated_at = now()
    WHERE s.id = p_id AND s.user_id = p_user_id AND s.revoked_at IS NULL;
$$;

CREATE OR REPLACE FUNCTION sessions_revoke_all_for_user(p_user_id uuid)
RETURNS void LANGUAGE sql AS $$
    UPDATE sessions s
    SET revoked_at = now(), updated_at = now()
    WHERE s.user_id = p_user_id AND s.revoked_at IS NULL;
$$;

CREATE OR REPLACE FUNCTION sessions_cleanup_expired(p_limit integer)
RETURNS integer LANGUAGE sql AS $$
    WITH stale AS (
        SELECT id
        FROM sessions
        WHERE expires_at <= now()
           OR (revoked_at IS NOT NULL AND revoked_at < now() - interval '7 days')
        LIMIT LEAST(GREATEST(COALESCE(p_limit, 1000), 1), 10000)
        FOR UPDATE SKIP LOCKED
    ),
    deleted AS (
        DELETE FROM sessions s USING stale WHERE s.id = stale.id
        RETURNING s.id
    )
    SELECT count(*)::integer FROM deleted;
$$;

CREATE OR REPLACE FUNCTION sessions_touch(
    p_id uuid,
    p_seen_at timestamptz,
    p_expires_at timestamptz,
    p_max_age interval
) RETURNS boolean LANGUAGE sql AS $$
    WITH touched AS (
        UPDATE sessions s
        SET last_seen_at = p_seen_at,
            expires_at = LEAST(p_expires_at, created_at + p_max_age),
            updated_at = now()
        WHERE s.id = p_id
          AND s.revoked_at IS NULL
          AND s.expires_at > now()
        RETURNING s.id
    )
    SELECT EXISTS (SELECT 1 FROM touched);
$$;

CREATE OR REPLACE FUNCTION sessions_list_for_user(p_user_id uuid, p_current_id uuid)
RETURNS TABLE (
    id uuid,
    created_at timestamptz,
    last_seen_at timestamptz,
    expires_at timestamptz,
    ip_address inet,
    user_agent text,
    browser text,
    browser_version text,
    os text,
    device_type text,
    country_code text,
    city text
) LANGUAGE sql STABLE AS $$
    SELECT s.id, s.created_at, s.last_seen_at, s.expires_at, s.ip_address,
           s.user_agent, s.browser, s.browser_version, s.os, s.device_type,
           s.country_code, s.city
    FROM sessions s
    WHERE s.user_id = p_user_id
      AND s.revoked_at IS NULL
      AND s.expires_at > now()
    ORDER BY (s.id = p_current_id) DESC, s.last_seen_at DESC, s.expires_at ASC, s.created_at DESC;
$$;
