DROP FUNCTION IF EXISTS payment_transactions_list(uuid, text, text[], timestamptz, timestamptz, text, integer, integer);
DROP FUNCTION IF EXISTS payment_transactions_count(uuid, text, text[], timestamptz, timestamptz, text);
DROP FUNCTION IF EXISTS payment_transactions_get(text, text);
DROP FUNCTION IF EXISTS payment_transactions_upsert(text, text, uuid, text, text, text, text, text, text, text, bigint, bigint, bigint, bigint, timestamptz, text, timestamptz);

DROP TABLE IF EXISTS payment_transactions;
