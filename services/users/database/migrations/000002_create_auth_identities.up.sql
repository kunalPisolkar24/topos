CREATE TABLE IF NOT EXISTS auth_identities (
    id                  uuid PRIMARY KEY,
    user_id             uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider            text NOT NULL CHECK (provider IN ('google', 'github', 'credential')),
    provider_account_id text NOT NULL,
    provider_email      text,
    password_hash       text,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT auth_identities_provider_identity_key UNIQUE (provider, provider_account_id),
    CONSTRAINT auth_identities_user_provider_key UNIQUE (user_id, provider),
    CONSTRAINT auth_identities_credential_hash_key CHECK (provider <> 'credential' OR password_hash IS NOT NULL)
);

CREATE OR REPLACE FUNCTION auth_identities_create(
    p_id uuid,
    p_user_id uuid,
    p_provider text,
    p_provider_account_id text,
    p_provider_email text,
    p_password_hash text
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO auth_identities (id, user_id, provider, provider_account_id, provider_email, password_hash)
    VALUES (p_id, p_user_id, p_provider, p_provider_account_id, lower(p_provider_email), NULLIF(p_password_hash, ''));
$$;

CREATE OR REPLACE FUNCTION users_get_credentials_by_email(p_email text)
RETURNS TABLE (
    user_id uuid,
    password_hash text
) LANGUAGE sql AS $$
    SELECT a.user_id, coalesce(a.password_hash, '')
    FROM auth_identities a
    WHERE a.provider = 'credential' AND a.provider_account_id = lower(p_email);
$$;

CREATE OR REPLACE FUNCTION auth_identities_get(p_provider text, p_provider_account_id text)
RETURNS TABLE (
    id uuid,
    user_id uuid,
    provider text,
    provider_account_id text,
    provider_email text,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT a.id, a.user_id, a.provider, a.provider_account_id, a.provider_email,
           a.created_at, a.updated_at
    FROM auth_identities a
    WHERE a.provider = p_provider AND a.provider_account_id = p_provider_account_id;
$$;

CREATE OR REPLACE FUNCTION auth_identities_for_user(p_user_id uuid)
RETURNS TABLE (
    id uuid,
    user_id uuid,
    provider text,
    provider_account_id text,
    provider_email text,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT a.id, a.user_id, a.provider, a.provider_account_id, a.provider_email,
           a.created_at, a.updated_at
    FROM auth_identities a
    WHERE a.user_id = p_user_id;
$$;
