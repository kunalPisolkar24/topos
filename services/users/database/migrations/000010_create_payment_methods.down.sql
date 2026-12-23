DROP FUNCTION IF EXISTS payment_methods_for_user(uuid, text);
DROP FUNCTION IF EXISTS payment_methods_get(text, text);
DROP FUNCTION IF EXISTS payment_methods_upsert(text, text, text, text, text, text, text, integer, integer, text, text, text, timestamptz, text, timestamptz);

DROP TABLE IF EXISTS payment_methods;
