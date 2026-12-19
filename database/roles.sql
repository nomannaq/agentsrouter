-- Development and test only. Production creates app once, by hand, with a real password.

do $$
begin
    if not exists (select from pg_roles where rolname = 'app') then
        create role app login password 'app' nosuperuser nocreatedb nocreaterole nobypassrls noinherit;
    end if;
end
$$;
