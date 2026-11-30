-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (5, 6));
UPDATE platform.schema_version SET version = 6;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 6);

DROP POLICY school_roles_create ON authz.school_roles;
DROP POLICY school_roles_change ON authz.school_roles;

-- Role-management permissions are nondelegable and seeded only to school_admin.
-- Use the legacy membership role as the RLS guard to avoid querying school_roles
-- from a policy applied to that same table. Application authorization still
-- checks the normalized active role assignments and permission catalog.
CREATE POLICY school_roles_create ON authz.school_roles
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND is_system = false
        AND created_by = nullif(current_setting('app.actor_id', true), '')::uuid
        AND revoked_at IS NULL
        AND EXISTS (
            SELECT 1
            FROM tenancy.memberships m
            WHERE m.school_id = authz.school_roles.school_id
              AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND m.status = 'active'
              AND m.role = 'school_admin'
        )
    );

CREATE POLICY school_roles_change ON authz.school_roles
    FOR UPDATE TO schoolos_runtime
    USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND revoked_at IS NULL
        AND EXISTS (
            SELECT 1
            FROM tenancy.memberships m
            WHERE m.school_id = authz.school_roles.school_id
              AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND m.status = 'active'
              AND m.role = 'school_admin'
        )
    )
    WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND created_by IS NOT NULL
    );

-- +goose Down
DROP POLICY school_roles_change ON authz.school_roles;
DROP POLICY school_roles_create ON authz.school_roles;

CREATE POLICY school_roles_create ON authz.school_roles
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND is_system = false
        AND created_by = nullif(current_setting('app.actor_id', true), '')::uuid
        AND revoked_at IS NULL
        AND EXISTS (
            SELECT 1
            FROM tenancy.membership_role_assignments a
            JOIN authz.school_roles actor_role
              ON actor_role.school_id = a.school_id
             AND actor_role.id = a.role_id
             AND actor_role.revoked_at IS NULL
            JOIN authz.role_permissions rp
              ON rp.school_id = actor_role.school_id
             AND rp.role_id = actor_role.id
            WHERE a.school_id = authz.school_roles.school_id
              AND a.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND a.revoked_at IS NULL
              AND rp.permission_key = 'school.roles.manage'
        )
    );

CREATE POLICY school_roles_change ON authz.school_roles
    FOR UPDATE TO schoolos_runtime
    USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND revoked_at IS NULL
        AND EXISTS (
            SELECT 1
            FROM tenancy.membership_role_assignments a
            JOIN authz.school_roles actor_role
              ON actor_role.school_id = a.school_id
             AND actor_role.id = a.role_id
             AND actor_role.revoked_at IS NULL
            JOIN authz.role_permissions rp
              ON rp.school_id = actor_role.school_id
             AND rp.role_id = actor_role.id
            WHERE a.school_id = authz.school_roles.school_id
              AND a.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND a.revoked_at IS NULL
              AND rp.permission_key = 'school.roles.manage'
        )
    )
    WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND created_by IS NOT NULL
    );

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (5, 6));
UPDATE platform.schema_version SET version = 5;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 5);
