-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (6, 7));
UPDATE platform.schema_version SET version = 7;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 7);

DROP POLICY school_roles_create ON authz.school_roles;
DROP POLICY school_roles_change ON authz.school_roles;

-- The application sets this transaction-local context only after checking the
-- normalized active role assignments and permission catalog. Avoid querying
-- school_roles from its own write policies, which recurses under forced RLS.
CREATE POLICY school_roles_create ON authz.school_roles
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND is_system = false
        AND created_by = nullif(current_setting('app.actor_id', true), '')::uuid
        AND revoked_at IS NULL
        AND current_setting('app.authz_school_roles_manage', true) = 'true'
    );

CREATE POLICY school_roles_change ON authz.school_roles
    FOR UPDATE TO schoolos_runtime
    USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND revoked_at IS NULL
        AND current_setting('app.authz_school_roles_manage', true) = 'true'
    )
    WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND NOT is_system
        AND created_by IS NOT NULL
        AND current_setting('app.authz_school_roles_manage', true) = 'true'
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

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (6, 7));
UPDATE platform.schema_version SET version = 6;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 6);
