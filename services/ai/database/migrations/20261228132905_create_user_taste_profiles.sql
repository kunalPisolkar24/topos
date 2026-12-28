-- migrate:up
CREATE TABLE IF NOT EXISTS user_taste_profiles (
    user_id         text PRIMARY KEY,
    total_weight    double precision NOT NULL DEFAULT 0
                    CHECK (total_weight >= 0),
    dense_vector    double precision[] NOT NULL
                    CHECK (cardinality(dense_vector) > 0),
    tag_weights     jsonb NOT NULL DEFAULT '{}'::jsonb
                    CHECK (jsonb_typeof(tag_weights) = 'object'),
    seen_post_ids   text[] NOT NULL DEFAULT '{}',
    embedding_model text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION user_taste_profiles_lock(
    p_user_id text
) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext(p_user_id));
END;
$$;

CREATE OR REPLACE FUNCTION user_taste_profiles_get(
    p_user_id text
) RETURNS TABLE (
    user_id text,
    total_weight double precision,
    dense_vector double precision[],
    tag_weights jsonb,
    seen_post_ids text[],
    embedding_model text,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql STABLE AS $$
    SELECT p.user_id, p.total_weight, p.dense_vector, p.tag_weights,
           p.seen_post_ids, p.embedding_model, p.created_at, p.updated_at
    FROM user_taste_profiles p
    WHERE p.user_id = p_user_id;
$$;

CREATE OR REPLACE FUNCTION user_taste_profiles_upsert(
    p_user_id text,
    p_total_weight double precision,
    p_dense_vector double precision[],
    p_tag_weights jsonb,
    p_seen_post_ids text[],
    p_embedding_model text
) RETURNS TABLE (
    user_id text,
    total_weight double precision,
    dense_vector double precision[],
    tag_weights jsonb,
    seen_post_ids text[],
    embedding_model text,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    INSERT INTO user_taste_profiles (
        user_id, total_weight, dense_vector, tag_weights, seen_post_ids, embedding_model
    )
    VALUES (
        p_user_id, p_total_weight, p_dense_vector, p_tag_weights, p_seen_post_ids, p_embedding_model
    )
    ON CONFLICT (user_id) DO UPDATE SET
        total_weight = EXCLUDED.total_weight,
        dense_vector = EXCLUDED.dense_vector,
        tag_weights = EXCLUDED.tag_weights,
        seen_post_ids = EXCLUDED.seen_post_ids,
        embedding_model = EXCLUDED.embedding_model,
        updated_at = now()
    RETURNING user_id, total_weight, dense_vector, tag_weights,
              seen_post_ids, embedding_model, created_at, updated_at;
$$;

-- migrate:down
DROP FUNCTION IF EXISTS user_taste_profiles_lock(text);
DROP FUNCTION IF EXISTS user_taste_profiles_get(text);
DROP FUNCTION IF EXISTS user_taste_profiles_upsert(text, double precision, double precision[], jsonb, text[], text);
DROP TABLE IF EXISTS user_taste_profiles;
