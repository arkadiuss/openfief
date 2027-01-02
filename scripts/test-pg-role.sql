-- The role the PostgreSQL tests connect as (scripts/test-pg.sh, and ci.yml's PostgreSQL 18). Like the role a cluster gives
-- the core, it owns its databases and is no superuser, who would pass every check of a privilege. It may create databases
-- and roles for the tests' own sake, and use the roles it creates.
CREATE ROLE openfief LOGIN CREATEDB CREATEROLE;
ALTER ROLE openfief SET createrole_self_grant = 'set, inherit';
-- One test gives an intent an ID from before such IDs were refused, which no foreign key lets through.
GRANT SET ON PARAMETER session_replication_role TO openfief;
