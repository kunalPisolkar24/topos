DROP FUNCTION IF EXISTS auth_identities_for_user(uuid);
DROP FUNCTION IF EXISTS auth_identities_get(text, text);
DROP FUNCTION IF EXISTS users_get_credentials_by_email(text);
DROP FUNCTION IF EXISTS auth_identities_create(uuid, uuid, text, text, text, text);

DROP TABLE IF EXISTS auth_identities;
