DROP FUNCTION IF EXISTS sessions_list_for_user(uuid, uuid);
DROP FUNCTION IF EXISTS sessions_touch(uuid, timestamptz, timestamptz, interval);
DROP FUNCTION IF EXISTS sessions_cleanup_expired(integer);
DROP FUNCTION IF EXISTS sessions_revoke_all_for_user(uuid);
DROP FUNCTION IF EXISTS sessions_revoke(uuid, uuid);
DROP FUNCTION IF EXISTS sessions_get_by_id(uuid);
DROP FUNCTION IF EXISTS sessions_create(uuid, uuid, timestamptz, inet, text, text, text, text, text, text, text);
DROP FUNCTION IF EXISTS register_oauth_user(uuid, uuid, text, text, timestamptz, text, text, text, text, text, text, text, text, uuid, timestamptz, inet, text, text, text, text, text, text, text);
DROP FUNCTION IF EXISTS register_user(uuid, uuid, text, text, text, text, text, text, text, text, text, uuid, timestamptz, inet, text, text, text, text, text, text, text);

DROP TABLE IF EXISTS sessions;
