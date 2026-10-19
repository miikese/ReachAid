-- Run as the migration owner. Provision reachaid_app's password separately.
-- The deployed application role must not own schema objects or the database.
GRANT CONNECT ON DATABASE reachaid TO reachaid_app;
GRANT USAGE ON SCHEMA public TO reachaid_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO reachaid_app;
REVOKE UPDATE, DELETE, TRUNCATE ON audit_logs FROM reachaid_app;
REVOKE ALL ON schema_migrations FROM reachaid_app;
GRANT SELECT ON schema_migrations TO reachaid_app;
