DROP FUNCTION IF EXISTS payment_events_cleanup(interval, integer);
DROP FUNCTION IF EXISTS payment_events_release(text);
DROP FUNCTION IF EXISTS payment_events_set_status(text, text, text);
DROP FUNCTION IF EXISTS payment_events_mark_failed(text, text, timestamptz);
DROP FUNCTION IF EXISTS payment_events_mark_applied(text, timestamptz);
DROP FUNCTION IF EXISTS payment_events_claim(integer, interval);
DROP FUNCTION IF EXISTS payment_events_get(text);
DROP FUNCTION IF EXISTS payment_events_create(text, text, text, timestamptz, text, text, text, uuid, text, text, text, jsonb);

DROP TABLE IF EXISTS payment_events;
