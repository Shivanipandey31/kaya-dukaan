DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'kaya_app') THEN
        BEGIN
            CREATE ROLE kaya_app NOLOGIN NOBYPASSRLS;
        EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
        END;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'kaya_system') THEN
        BEGIN
            CREATE ROLE kaya_system NOLOGIN BYPASSRLS;
        EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
        END;
    END IF;
    IF NOT pg_has_role(current_user, 'kaya_app', 'SET') THEN
        BEGIN
            GRANT kaya_app TO CURRENT_USER;
        EXCEPTION WHEN unique_violation THEN NULL;
        END;
    END IF;
    IF NOT pg_has_role(current_user, 'kaya_system', 'SET') THEN
        BEGIN
            GRANT kaya_system TO CURRENT_USER;
        EXCEPTION WHEN unique_violation THEN NULL;
        END;
    END IF;
END $$;
