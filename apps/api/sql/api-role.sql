-- Gives the API its own login that owns the pouch schema and can't reach other schemas.
-- Run it as postgres in the Supabase SQL editor (see "Database login" in the README). It's safe to
-- run again, and it must be: whatever postgres creates in pouch belongs to postgres until this
-- script hands it over.
begin;

do $$
begin
  if not exists (select from pg_roles where rolname = 'pouch_api') then
    create role pouch_api login;
  end if;
end $$;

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

-- pouch_api gets nothing in auth: Supabase won't let postgres share auth.users. The foreign keys
-- to auth.users that postgres created keep working, including what deleting a user does to them.

commit;
