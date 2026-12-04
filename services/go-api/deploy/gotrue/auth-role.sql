SET client_min_messages = warning;

SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION', :'auth_role')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'auth_role') \gexec

ALTER ROLE :"auth_role" PASSWORD :'pw';
ALTER ROLE :"auth_role" SET search_path = auth;

SELECT set_config('altune.auth_role', :'auth_role', false) \gset
CREATE SCHEMA IF NOT EXISTS auth AUTHORIZATION :"auth_role";
ALTER SCHEMA auth OWNER TO :"auth_role";

DO $$
DECLARE
    r record;
    target text := current_setting('altune.auth_role');
BEGIN
    FOR r IN
        SELECT format('ALTER %s %s OWNER TO %I',
                   CASE c.relkind WHEN 'r' THEN 'TABLE' WHEN 'p' THEN 'TABLE' WHEN 'v' THEN 'VIEW'
                                  WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE' WHEN 'f' THEN 'FOREIGN TABLE' END,
                   c.oid::regclass, target) AS stmt
        FROM pg_class c
        WHERE c.relnamespace = 'auth'::regnamespace
          AND c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
          AND pg_get_userbyid(c.relowner) <> target
          AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid AND d.deptype IN ('a', 'e', 'i'))
        UNION ALL
        SELECT format('ALTER FUNCTION %s OWNER TO %I', p.oid::regprocedure, target)
        FROM pg_proc p
        WHERE p.pronamespace = 'auth'::regnamespace
          AND p.prokind IN ('f', 'p')
          AND pg_get_userbyid(p.proowner) <> target
          AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e')
        UNION ALL
        SELECT format('ALTER %s %s OWNER TO %I', CASE t.typtype WHEN 'd' THEN 'DOMAIN' ELSE 'TYPE' END, t.oid::regtype, target)
        FROM pg_type t
        WHERE t.typnamespace = 'auth'::regnamespace
          AND t.typtype IN ('e', 'd')
          AND pg_get_userbyid(t.typowner) <> target
    LOOP
        EXECUTE r.stmt;
    END LOOP;
END
$$;

GRANT USAGE ON SCHEMA auth TO :"owner_role";
GRANT SELECT ON ALL TABLES IN SCHEMA auth TO :"owner_role";
GRANT SELECT ON ALL SEQUENCES IN SCHEMA auth TO :"owner_role";
ALTER DEFAULT PRIVILEGES FOR ROLE :"auth_role" IN SCHEMA auth GRANT SELECT ON TABLES TO :"owner_role";
ALTER DEFAULT PRIVILEGES FOR ROLE :"auth_role" IN SCHEMA auth GRANT SELECT ON SEQUENCES TO :"owner_role";
