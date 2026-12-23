DROP FUNCTION IF EXISTS payment_customers_get(text, text);
DROP FUNCTION IF EXISTS payment_customers_upsert(text, text, uuid, text, text, text, timestamptz);

DROP TABLE IF EXISTS payment_customers;
