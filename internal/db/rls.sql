DO $$
DECLARE
    app text := '__APP__';
    sys text := '__SYSTEM__';
    t text;
    seq text;
    shop text := $q$NULLIF(current_setting('app.shop_id', true), '')::bigint$q$;
BEGIN
    IF NOT has_schema_privilege(app, current_schema(), 'USAGE') OR NOT has_schema_privilege(sys, current_schema(), 'USAGE') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO %I, %I', current_schema(), app, sys);
    END IF;

    EXECUTE format('GRANT SELECT, UPDATE ON shops TO %I', app);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON shops TO %I', sys);
    EXECUTE format('GRANT USAGE ON SEQUENCE %s TO %I', pg_get_serial_sequence('shops', 'id'), sys);
    ALTER TABLE shops ENABLE ROW LEVEL SECURITY;
    ALTER TABLE shops FORCE ROW LEVEL SECURITY;
    DROP POLICY IF EXISTS shop_isolation ON shops;
    EXECUTE format('CREATE POLICY shop_isolation ON shops TO %I USING (id = %s) WITH CHECK (id = %s)', app, shop, shop);
    DROP POLICY IF EXISTS system_access ON shops;
    EXECUTE format('CREATE POLICY system_access ON shops TO %I USING (true) WITH CHECK (true)', sys);

    FOR t IN
        SELECT c.table_name FROM information_schema.columns c
        JOIN information_schema.tables tb ON tb.table_schema = c.table_schema AND tb.table_name = c.table_name
        WHERE c.table_schema = current_schema() AND c.column_name = 'shop_id' AND tb.table_type = 'BASE TABLE'
        ORDER BY 1
    LOOP
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO %I, %I', t, app, sys);
        FOR seq IN
            SELECT d.objid::regclass::text FROM pg_depend d JOIN pg_class s ON s.oid = d.objid AND s.relkind = 'S'
            WHERE d.refobjid = quote_ident(t)::regclass AND d.deptype IN ('a', 'i')
        LOOP
            EXECUTE format('GRANT USAGE ON SEQUENCE %s TO %I, %I', seq, app, sys);
        END LOOP;
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('DROP POLICY IF EXISTS shop_isolation ON %I', t);
        EXECUTE format('CREATE POLICY shop_isolation ON %I TO %I USING (shop_id = %s) WITH CHECK (shop_id = %s)', t, app, shop, shop);
        EXECUTE format('DROP POLICY IF EXISTS system_access ON %I', t);
        EXECUTE format('CREATE POLICY system_access ON %I TO %I USING (true) WITH CHECK (true)', t, sys);
    END LOOP;
END $$;
