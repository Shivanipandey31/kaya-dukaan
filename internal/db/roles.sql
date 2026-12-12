DO $$
DECLARE
    app text := '__APP__';
    sys text := '__SYSTEM__';
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app) THEN
        BEGIN
            EXECUTE format('CREATE ROLE %I NOLOGIN NOBYPASSRLS', app);
        EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
        END;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = sys) THEN
        BEGIN
            EXECUTE format('CREATE ROLE %I NOLOGIN NOBYPASSRLS', sys);
        EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
        END;
    END IF;
    IF NOT pg_has_role(current_user, app, 'SET') THEN
        BEGIN
            EXECUTE format('GRANT %I TO CURRENT_USER WITH INHERIT FALSE', app);
        EXCEPTION WHEN unique_violation THEN NULL;
        END;
    END IF;
    IF NOT pg_has_role(current_user, sys, 'SET') THEN
        BEGIN
            EXECUTE format('GRANT %I TO CURRENT_USER WITH INHERIT FALSE', sys);
        EXCEPTION WHEN unique_violation THEN NULL;
        END;
    END IF;
END $$;
