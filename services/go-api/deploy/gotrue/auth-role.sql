SET client_min_messages = warning;

DO $$
DECLARE
    auth_role text := current_setting('altune.auth_role');
    owner_role text := current_setting('altune.owner_role');
    r record;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = auth_role) THEN
        EXECUTE format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION', auth_role);
    END IF;
    BEGIN
        EXECUTE format('ALTER ROLE %I PASSWORD %L', auth_role, current_setting('altune.auth_password'));
    EXCEPTION WHEN OTHERS THEN
        RAISE EXCEPTION 'setting the password of % failed (SQLSTATE %)', auth_role, SQLSTATE;
    END;
    EXECUTE format('ALTER ROLE %I SET search_path = auth', auth_role);
    EXECUTE format('CREATE SCHEMA IF NOT EXISTS auth AUTHORIZATION %I', auth_role);
    EXECUTE format('ALTER SCHEMA auth OWNER TO %I', auth_role);

    FOR r IN
        SELECT format('ALTER %s %s OWNER TO %I',
                   CASE c.relkind WHEN 'r' THEN 'TABLE' WHEN 'p' THEN 'TABLE' WHEN 'v' THEN 'VIEW'
                                  WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE' WHEN 'f' THEN 'FOREIGN TABLE' END,
                   c.oid::regclass, auth_role) AS stmt
        FROM pg_class c
        WHERE c.relnamespace = 'auth'::regnamespace
          AND c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
          AND pg_get_userbyid(c.relowner) <> auth_role
          AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid AND d.deptype IN ('a', 'e', 'i'))
        UNION ALL
        SELECT format('ALTER FUNCTION %s OWNER TO %I', p.oid::regprocedure, auth_role)
        FROM pg_proc p
        WHERE p.pronamespace = 'auth'::regnamespace
          AND p.prokind IN ('f', 'p')
          AND pg_get_userbyid(p.proowner) <> auth_role
          AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e')
        UNION ALL
        SELECT format('ALTER %s %s OWNER TO %I', CASE t.typtype WHEN 'd' THEN 'DOMAIN' ELSE 'TYPE' END, t.oid::regtype, auth_role)
        FROM pg_type t
        WHERE t.typnamespace = 'auth'::regnamespace
          AND t.typtype IN ('e', 'd')
          AND pg_get_userbyid(t.typowner) <> auth_role
    LOOP
        EXECUTE r.stmt;
    END LOOP;

    EXECUTE format('GRANT USAGE ON SCHEMA auth TO %I', owner_role);
    EXECUTE format('GRANT SELECT ON ALL TABLES IN SCHEMA auth TO %I', owner_role);
    EXECUTE format('GRANT SELECT ON ALL SEQUENCES IN SCHEMA auth TO %I', owner_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA auth GRANT SELECT ON TABLES TO %I', auth_role, owner_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA auth GRANT SELECT ON SEQUENCES TO %I', auth_role, owner_role);
END
$$;
