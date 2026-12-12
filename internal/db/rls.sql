DO $$
DECLARE
    t text;
    seq text;
    shop text := $q$NULLIF(current_setting('app.shop_id', true), '')::bigint$q$;
BEGIN
    IF NOT has_schema_privilege('kaya_app', current_schema(), 'USAGE') OR NOT has_schema_privilege('kaya_system', current_schema(), 'USAGE') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO kaya_app, kaya_system', current_schema());
    END IF;

    GRANT SELECT, UPDATE ON shops TO kaya_app;
    GRANT SELECT, INSERT, UPDATE, DELETE ON shops TO kaya_system;
    EXECUTE format('GRANT USAGE ON SEQUENCE %s TO kaya_system', pg_get_serial_sequence('shops', 'id'));
    ALTER TABLE shops ENABLE ROW LEVEL SECURITY;
    ALTER TABLE shops FORCE ROW LEVEL SECURITY;
    DROP POLICY IF EXISTS shop_isolation ON shops;
    EXECUTE format('CREATE POLICY shop_isolation ON shops TO kaya_app USING (id = %s) WITH CHECK (id = %s)', shop, shop);

    FOR t IN
        SELECT c.table_name FROM information_schema.columns c
        JOIN information_schema.tables tb ON tb.table_schema = c.table_schema AND tb.table_name = c.table_name
        WHERE c.table_schema = current_schema() AND c.column_name = 'shop_id' AND tb.table_type = 'BASE TABLE'
        ORDER BY 1
    LOOP
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO kaya_app, kaya_system', t);
        FOR seq IN
            SELECT d.objid::regclass::text FROM pg_depend d JOIN pg_class s ON s.oid = d.objid AND s.relkind = 'S'
            WHERE d.refobjid = quote_ident(t)::regclass AND d.deptype IN ('a', 'i')
        LOOP
            EXECUTE format('GRANT USAGE ON SEQUENCE %s TO kaya_app, kaya_system', seq);
        END LOOP;
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('DROP POLICY IF EXISTS shop_isolation ON %I', t);
        EXECUTE format('CREATE POLICY shop_isolation ON %I TO kaya_app USING (shop_id = %s) WITH CHECK (shop_id = %s)', t, shop, shop);
    END LOOP;
END $$;
