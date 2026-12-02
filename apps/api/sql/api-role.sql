-- One-time setup: give the API its own login that owns the pouch schema and can't reach other schemas.
-- Run as postgres in the Supabase SQL editor, then set a password (see "Database login" in the README).
begin;

create role pouch_api login;

-- Lets the current user hand pouch objects over to pouch_api.
grant pouch_api to current_user;

create schema if not exists pouch;
alter schema pouch owner to pouch_api;
do $$
declare r record;
begin
  -- Changing a table's owner also moves its indexes and sequences.
  for r in select c.oid::regclass as name from pg_class c
           join pg_namespace n on n.oid = c.relnamespace
           where n.nspname = 'pouch' and c.relkind = 'r' loop
    execute format('alter table %s owner to pouch_api', r.name);
  end loop;
  for r in select t.oid::regtype as name from pg_type t
           join pg_namespace n on n.oid = t.typnamespace
           where n.nspname = 'pouch' and t.typtype = 'e' loop
    execute format('alter type %s owner to pouch_api', r.name);
  end loop;
  for r in select p.oid::regprocedure as name from pg_proc p
           join pg_namespace n on n.oid = p.pronamespace
           where n.nspname = 'pouch' loop
    execute format('alter function %s owner to pouch_api', r.name);
  end loop;
end $$;

-- The only thing it needs outside pouch: linking lists, members and items to Supabase users.
grant usage on schema auth to pouch_api;
grant references (id) on auth.users to pouch_api;

commit;
