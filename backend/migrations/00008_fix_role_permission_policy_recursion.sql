-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (7, 8));
UPDATE platform.schema_version SET version = 8;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 8);

DROP POLICY role_permissions_change ON authz.role_permissions;
DROP POLICY role_permissions_remove ON authz.role_permissions;

CREATE POLICY role_permissions_change ON authz.role_permissions
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND current_setting('app.authz_school_roles_manage', true) = 'true'
        AND EXISTS (
            SELECT 1 FROM authz.school_roles r
            WHERE r.school_id = role_permissions.school_id
              AND r.id = role_permissions.role_id
              AND NOT r.is_system
              AND r.revoked_at IS NULL
        )
        AND EXISTS (
            SELECT 1 FROM authz.permission_catalog p
            WHERE p.permission_key = role_permissions.permission_key
              AND p.active
              AND p.delegable
        )
    );

CREATE POLICY role_permissions_remove ON authz.role_permissions
    FOR DELETE TO schoolos_runtime USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND current_setting('app.authz_school_roles_manage', true) = 'true'
        AND EXISTS (
            SELECT 1 FROM authz.school_roles r
            WHERE r.school_id = role_permissions.school_id
              AND r.id = role_permissions.role_id
              AND NOT r.is_system
              AND r.revoked_at IS NULL
        )
    );

-- +goose Down
DROP POLICY role_permissions_remove ON authz.role_permissions;
DROP POLICY role_permissions_change ON authz.role_permissions;

CREATE POLICY role_permissions_change ON authz.role_permissions
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM authz.school_roles r
            WHERE r.school_id = role_permissions.school_id
              AND r.id = role_permissions.role_id
              AND NOT r.is_system
              AND r.revoked_at IS NULL
        )
        AND EXISTS (
            SELECT 1 FROM authz.permission_catalog p
            WHERE p.permission_key = role_permissions.permission_key
              AND p.active
              AND p.delegable
        )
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
            WHERE a.school_id = role_permissions.school_id
              AND a.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND a.revoked_at IS NULL
              AND rp.permission_key = 'school.roles.manage'
        )
    );

CREATE POLICY role_permissions_remove ON authz.role_permissions
    FOR DELETE TO schoolos_runtime USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM authz.school_roles r
            WHERE r.school_id = role_permissions.school_id
              AND r.id = role_permissions.role_id
              AND NOT r.is_system
              AND r.revoked_at IS NULL
        )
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
            WHERE a.school_id = role_permissions.school_id
              AND a.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND a.revoked_at IS NULL
              AND rp.permission_key = 'school.roles.manage'
        )
    );

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (7, 8));
UPDATE platform.schema_version SET version = 7;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 7);
