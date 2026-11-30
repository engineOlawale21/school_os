-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (8, 9));
UPDATE platform.schema_version SET version = 9;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 9);

DROP POLICY school_roles_read ON authz.school_roles;
CREATE POLICY school_roles_read ON authz.school_roles
    FOR SELECT TO schoolos_runtime USING (
        EXISTS (
            SELECT 1 FROM tenancy.memberships m
            WHERE m.school_id = school_roles.school_id
              AND m.user_id = coalesce(
                  nullif(current_setting('app.actor_id', true), '')::uuid,
                  nullif(current_setting('app.auth_user_id', true), '')::uuid
              )
              AND m.status = 'active'
        )
    );

-- Application queries explicitly filter revoked_at IS NULL for normal role
-- listings and authorization. Keeping revoked rows visible to the same active
-- school member lets PostgreSQL evaluate the UPDATE result during audited
-- revocation without turning that transition into an RLS denial.

-- +goose Down
DROP POLICY school_roles_read ON authz.school_roles;
CREATE POLICY school_roles_read ON authz.school_roles
    FOR SELECT TO schoolos_runtime USING (
        revoked_at IS NULL
        AND EXISTS (
            SELECT 1 FROM tenancy.memberships m
            WHERE m.school_id = school_roles.school_id
              AND m.user_id = coalesce(
                  nullif(current_setting('app.actor_id', true), '')::uuid,
                  nullif(current_setting('app.auth_user_id', true), '')::uuid
              )
              AND m.status = 'active'
        )
    );

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (8, 9));
UPDATE platform.schema_version SET version = 8;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 8);
