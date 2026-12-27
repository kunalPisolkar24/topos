CREATE OR REPLACE FUNCTION db_ping()
RETURNS TABLE (ok boolean)
LANGUAGE sql AS $$
    SELECT true AS ok;
$$;
