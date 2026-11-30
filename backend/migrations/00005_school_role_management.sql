-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (4, 5));
UPDATE platform.schema_version SET version = 5;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 5);

DELETE FROM authz.role_permissions rp
USING authz.school_roles r
WHERE rp.school_id = r.school_id
  AND rp.role_id = r.id
  AND r.is_system
  AND r.role_key <> 'school_admin'
  AND rp.permission_key = 'school.roles.read';

GRANT INSERT ON authz.school_roles TO schoolos_runtime;
GRANT UPDATE(display_name, mfa_required, updated_at, revoked_at)
    ON authz.school_roles TO schoolos_runtime;
GRANT INSERT, DELETE ON authz.role_permissions TO schoolos_runtime;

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

CREATE POLICY identity_audit_role_management ON audit.identity_events
    FOR INSERT TO schoolos_runtime WITH CHECK (
        actor_user_id = nullif(current_setting('app.actor_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) = 'role_management'
        AND event_type IN (
            'identity.role_created',
            'identity.role_updated',
            'identity.role_revoked'
        )
    );

-- +goose Down
DROP POLICY identity_audit_role_management ON audit.identity_events;
DROP POLICY role_permissions_remove ON authz.role_permissions;
DROP POLICY role_permissions_change ON authz.role_permissions;
DROP POLICY school_roles_change ON authz.school_roles;
DROP POLICY school_roles_create ON authz.school_roles;
REVOKE INSERT, DELETE ON authz.role_permissions FROM schoolos_runtime;
REVOKE INSERT ON authz.school_roles FROM schoolos_runtime;
REVOKE UPDATE(display_name, mfa_required, updated_at, revoked_at)
    ON authz.school_roles FROM schoolos_runtime;

INSERT INTO authz.role_permissions(school_id, role_id, permission_key)
SELECT r.school_id, r.id, 'school.roles.read'
FROM authz.school_roles r
WHERE r.is_system AND r.role_key <> 'school_admin'
  AND NOT EXISTS (
      SELECT 1 FROM authz.role_permissions rp
      WHERE rp.school_id = r.school_id
        AND rp.role_id = r.id
        AND rp.permission_key = 'school.roles.read'
  );

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (4, 5));
UPDATE platform.schema_version SET version = 4;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 4);
