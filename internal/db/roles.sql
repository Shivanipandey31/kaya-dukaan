DO $$
DECLARE
    app text := '__APP__';
    sys text := '__SYSTEM__';
    pg16 boolean := current_setting('server_version_num')::int >= 160000;
    r text;
    member boolean;
BEGIN
    FOREACH r IN ARRAY ARRAY[app, sys] LOOP
        IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) THEN
            BEGIN
                EXECUTE format('CREATE ROLE %I NOLOGIN NOBYPASSRLS', r);
            EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
            END;
        END IF;
        IF pg16 THEN
            member := pg_has_role(current_user, r, 'SET');
        ELSE
            member := pg_has_role(current_user, r, 'MEMBER');
        END IF;
        IF NOT member THEN
            BEGIN
                IF pg16 THEN
                    EXECUTE format('GRANT %I TO CURRENT_USER WITH INHERIT FALSE', r);
                ELSE
                    EXECUTE format('GRANT %I TO CURRENT_USER', r);
                END IF;
            EXCEPTION WHEN unique_violation THEN NULL;
            END;
        END IF;
    END LOOP;
    IF pg_has_role(current_user, (SELECT datdba FROM pg_database WHERE datname = current_database()), 'MEMBER') THEN
        EXECUTE format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', current_database());
    END IF;
END $$;
