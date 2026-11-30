-- +goose Up
-- SELECT FOR SHARE needs an UPDATE policy as well as UPDATE privilege.
-- Grant only a no-op guard column, never mutable business state.
ALTER TABLE identity.users ADD COLUMN lock_guard boolean NOT NULL DEFAULT false CHECK (lock_guard = false);
ALTER TABLE tenancy.schools ADD COLUMN lock_guard boolean NOT NULL DEFAULT false CHECK (lock_guard = false);
ALTER TABLE tenancy.memberships ADD COLUMN lock_guard boolean NOT NULL DEFAULT false CHECK (lock_guard = false);
REVOKE UPDATE(status) ON identity.users, tenancy.schools, tenancy.memberships FROM schoolos_runtime;
GRANT UPDATE(lock_guard) ON identity.users, tenancy.schools, tenancy.memberships TO schoolos_runtime;

CREATE POLICY user_lock ON identity.users FOR UPDATE TO schoolos_runtime
USING (EXISTS (SELECT 1 FROM identity.sessions s WHERE s.user_id = users.id))
WITH CHECK (lock_guard = false);
CREATE POLICY membership_lock ON tenancy.memberships FOR UPDATE TO schoolos_runtime
USING (user_id = nullif(current_setting('app.actor_id', true), '')::uuid
    AND (nullif(current_setting('app.school_id', true), '') IS NULL
        OR school_id = nullif(current_setting('app.school_id', true), '')::uuid))
WITH CHECK (lock_guard = false);
CREATE POLICY school_lock ON tenancy.schools FOR UPDATE TO schoolos_runtime
USING (status = 'active' AND EXISTS (
    SELECT 1 FROM tenancy.memberships m WHERE m.school_id = schools.id
        AND m.status = 'active'
        AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid))
WITH CHECK (lock_guard = false);

ALTER TABLE platform.schema_version DROP CONSTRAINT schema_version_version_check;
UPDATE platform.schema_version SET version = 2;
ALTER TABLE platform.schema_version ADD CHECK (version = 2);

-- +goose Down
DROP POLICY school_lock ON tenancy.schools;
DROP POLICY membership_lock ON tenancy.memberships;
DROP POLICY user_lock ON identity.users;
ALTER TABLE tenancy.memberships DROP COLUMN lock_guard;
ALTER TABLE tenancy.schools DROP COLUMN lock_guard;
ALTER TABLE identity.users DROP COLUMN lock_guard;
GRANT UPDATE(status) ON identity.users, tenancy.schools, tenancy.memberships TO schoolos_runtime;
ALTER TABLE platform.schema_version DROP CONSTRAINT schema_version_version_check;
UPDATE platform.schema_version SET version = 1;
ALTER TABLE platform.schema_version ADD CHECK (version = 1);
