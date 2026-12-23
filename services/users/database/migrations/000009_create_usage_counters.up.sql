CREATE TABLE IF NOT EXISTS usage_counters (
    user_id     uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    usage_day   date NOT NULL,
    daily_count integer NOT NULL DEFAULT 0 CHECK (daily_count >= 0),
    total_count bigint NOT NULL DEFAULT 0 CHECK (total_count >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION usage_consume(
    p_user_id uuid,
    p_day date,
    p_limit integer
) RETURNS TABLE (
    allowed boolean,
    usage_day date,
    daily_count integer,
    total_count bigint
) LANGUAGE sql AS $$
    WITH claimed AS (
        INSERT INTO usage_counters AS uc (user_id, usage_day, daily_count, total_count)
        VALUES (p_user_id, p_day, 1, 1)
        ON CONFLICT (user_id) DO UPDATE
           SET usage_day = GREATEST(uc.usage_day, p_day),
               daily_count = CASE WHEN uc.usage_day < p_day THEN 1 ELSE uc.daily_count + 1 END,
               total_count = uc.total_count + 1,
               updated_at = now()
         WHERE p_limit <= 0
            OR (CASE WHEN uc.usage_day < p_day THEN 0 ELSE uc.daily_count END) < p_limit
        RETURNING uc.usage_day, uc.daily_count, uc.total_count
    )
    SELECT true, usage_day, daily_count, total_count FROM claimed
    UNION ALL
    SELECT false, u.usage_day, u.daily_count, u.total_count
      FROM usage_counters u
     WHERE u.user_id = p_user_id
       AND NOT EXISTS (SELECT 1 FROM claimed);
$$;

CREATE OR REPLACE FUNCTION usage_get(
    p_user_id uuid,
    p_day date,
    p_limit integer
) RETURNS TABLE (
    usage_day date,
    daily_count integer,
    total_count bigint,
    remaining integer
) LANGUAGE sql STABLE AS $$
    SELECT coalesce(u.usage_day, p_day),
           CASE WHEN u.usage_day IS NULL OR u.usage_day < p_day THEN 0 ELSE u.daily_count END,
           coalesce(u.total_count, 0),
           CASE WHEN p_limit <= 0 THEN -1
                WHEN u.usage_day IS NULL OR u.usage_day < p_day OR u.daily_count = 0 THEN p_limit
                ELSE greatest(p_limit - u.daily_count, 0) END
      FROM (SELECT 1) AS seed
      LEFT JOIN usage_counters u ON u.user_id = p_user_id;
$$;
