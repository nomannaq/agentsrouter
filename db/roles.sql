-- Local development only: runs once, when Docker creates the database.
-- The dashboard gets its own user. The core's schema belongs to agentsrouter, so
-- the dashboard's connection can't read or change balances and keys.
CREATE ROLE dashboard LOGIN PASSWORD 'dashboard';
GRANT USAGE, CREATE ON SCHEMA public TO dashboard;
