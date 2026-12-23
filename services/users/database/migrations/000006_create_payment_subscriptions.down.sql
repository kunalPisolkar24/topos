DROP FUNCTION IF EXISTS payment_subscriptions_sweep_cancel(text, text, timestamptz);
DROP FUNCTION IF EXISTS payment_subscriptions_due(text, timestamptz, integer);
DROP FUNCTION IF EXISTS payment_subscriptions_for_user(uuid);
DROP FUNCTION IF EXISTS payment_subscriptions_get(text, text);
DROP FUNCTION IF EXISTS payment_subscriptions_upsert(text, text, uuid, text, text, text, text, text, text, timestamptz, timestamptz, timestamptz, timestamptz, timestamptz, timestamptz, timestamptz, timestamptz, timestamptz, text, timestamptz);

DROP TABLE IF EXISTS payment_subscriptions;
