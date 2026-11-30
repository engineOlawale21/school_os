-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (3, 4));
UPDATE platform.schema_version SET version = 4;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 4);

ALTER TABLE identity.users
    DROP CONSTRAINT users_status_check,
    ADD CONSTRAINT users_status_check
        CHECK (status IN ('pending', 'active', 'suspended', 'disabled'));

ALTER TABLE tenancy.memberships
    DROP CONSTRAINT memberships_status_check,
    ADD CONSTRAINT memberships_status_check
        CHECK (status IN ('active', 'suspended', 'revoked')),
    DROP CONSTRAINT memberships_role_check,
    ADD CONSTRAINT memberships_role_check
        CHECK (role IN (
            'school_admin', 'academic_officer', 'teacher', 'finance_officer',
            'gate_officer', 'student', 'guardian', 'safeguarding_moderator',
            'custom'
        ));

ALTER TABLE audit.identity_events
    ALTER COLUMN actor_user_id DROP NOT NULL,
    DROP CONSTRAINT identity_events_event_type_check,
    ADD CONSTRAINT identity_events_event_type_check CHECK (event_type IN (
        'identity.user_registered',
        'identity.email_verified',
        'identity.session_created',
        'identity.mfa_enabled',
        'identity.mfa_disabled',
        'identity.recovery_code_used',
        'identity.recovery_codes_generated',
        'identity.password_reset',
        'identity.admin_bootstrapped',
        'identity.platform_operator_provisioned',
        'identity.platform_operator_revoked',
        'identity.role_created',
        'identity.role_updated',
        'identity.role_assigned',
        'identity.role_revoked',
        'identity.invitation_created',
        'identity.invitation_accepted',
        'identity.invitation_revoked',
        'identity.membership_suspended',
        'identity.membership_reactivated',
        'identity.student_account_linked',
        'identity.student_account_link_revoked'
    ));

CREATE SCHEMA authz;

CREATE TABLE authz.permission_catalog (
    permission_key text PRIMARY KEY
        CHECK (length(permission_key) BETWEEN 3 AND 128),
    description text NOT NULL
        CHECK (length(btrim(description)) BETWEEN 1 AND 500),
    delegable boolean NOT NULL DEFAULT false,
    requires_mfa boolean NOT NULL DEFAULT false,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO authz.permission_catalog
    (permission_key, description, delegable, requires_mfa)
VALUES
    ('school.profile.read', 'Read the basic profile of an authorized school', true, false),
    ('school.roles.read', 'Read roles and their permissions in an authorized school', true, false),
    ('school.membership.invite', 'Create and revoke school membership invitations', false, true),
    ('school.membership.manage', 'Suspend, reactivate or revoke school memberships', false, true),
    ('school.roles.manage', 'Create and update custom school roles', false, true),
    ('school.roles.assign', 'Assign and revoke roles for school memberships', false, true);

CREATE TABLE authz.school_roles (
    id uuid PRIMARY KEY,
    school_id uuid NOT NULL REFERENCES tenancy.schools(id) ON DELETE RESTRICT,
    role_key text NOT NULL
        CHECK (role_key ~ '^[a-z][a-z0-9_]{1,63}$'),
    display_name text NOT NULL
        CHECK (length(btrim(display_name)) BETWEEN 1 AND 120),
    is_system boolean NOT NULL DEFAULT false,
    mfa_required boolean NOT NULL DEFAULT false,
    created_by uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    UNIQUE (school_id, id),
    UNIQUE (school_id, role_key),
    CHECK (updated_at >= created_at),
    CHECK (revoked_at IS NULL OR revoked_at >= created_at),
    CHECK (NOT is_system OR created_by IS NULL)
);
CREATE UNIQUE INDEX school_roles_custom_name_active
    ON authz.school_roles(school_id, lower(display_name))
    WHERE NOT is_system AND revoked_at IS NULL;

CREATE TABLE authz.role_permissions (
    school_id uuid NOT NULL,
    role_id uuid NOT NULL,
    permission_key text NOT NULL
        REFERENCES authz.permission_catalog(permission_key) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    PRIMARY KEY (school_id, role_id, permission_key),
    FOREIGN KEY (school_id, role_id)
        REFERENCES authz.school_roles(school_id, id) ON DELETE RESTRICT
);

CREATE TABLE tenancy.membership_role_assignments (
    id uuid PRIMARY KEY,
    school_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role_id uuid NOT NULL,
    assigned_by uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    assigned_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    FOREIGN KEY (school_id, user_id)
        REFERENCES tenancy.memberships(school_id, user_id) ON DELETE RESTRICT,
    FOREIGN KEY (school_id, role_id)
        REFERENCES authz.school_roles(school_id, id) ON DELETE RESTRICT,
    CHECK (revoked_at IS NULL OR revoked_at >= assigned_at)
);
CREATE UNIQUE INDEX membership_role_assignments_active
    ON tenancy.membership_role_assignments(school_id, user_id, role_id)
    WHERE revoked_at IS NULL;
CREATE INDEX membership_role_assignments_user_school
    ON tenancy.membership_role_assignments(user_id, school_id)
    WHERE revoked_at IS NULL;

CREATE TABLE identity.platform_operators (
    user_id uuid PRIMARY KEY REFERENCES identity.users(id) ON DELETE RESTRICT,
    granted_by uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    granted_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    CHECK (revoked_at IS NULL OR revoked_at >= granted_at)
);

WITH builtin_roles(role_key, display_name, mfa_required) AS (
    VALUES
        ('school_admin', 'School administrator', true),
        ('academic_officer', 'Academic officer', true),
        ('teacher', 'Teacher', true),
        ('finance_officer', 'Finance officer', true),
        ('gate_officer', 'Gate officer', false),
        ('student', 'Student', true),
        ('guardian', 'Guardian', true),
        ('safeguarding_moderator', 'Safeguarding moderator', true)
)
INSERT INTO authz.school_roles
    (id, school_id, role_key, display_name, is_system, mfa_required)
SELECT gen_random_uuid(), s.id, r.role_key, r.display_name, true, r.mfa_required
FROM tenancy.schools s
CROSS JOIN builtin_roles r;

INSERT INTO authz.role_permissions
    (school_id, role_id, permission_key)
SELECT r.school_id, r.id, p.permission_key
FROM authz.school_roles r
CROSS JOIN authz.permission_catalog p
WHERE p.permission_key IN ('school.profile.read', 'school.roles.read');

INSERT INTO authz.role_permissions
    (school_id, role_id, permission_key)
SELECT r.school_id, r.id, p.permission_key
FROM authz.school_roles r
CROSS JOIN authz.permission_catalog p
WHERE r.role_key = 'school_admin'
  AND p.permission_key IN (
      'school.membership.invite',
      'school.membership.manage',
      'school.roles.manage',
      'school.roles.assign'
  );

INSERT INTO tenancy.membership_role_assignments
    (id, school_id, user_id, role_id, assigned_at, revoked_at)
SELECT gen_random_uuid(), m.school_id, m.user_id, r.id, m.created_at, m.revoked_at
FROM tenancy.memberships m
JOIN authz.school_roles r
  ON r.school_id = m.school_id AND r.role_key = m.role;

ALTER TABLE authz.permission_catalog ENABLE ROW LEVEL SECURITY;
ALTER TABLE authz.permission_catalog FORCE ROW LEVEL SECURITY;
ALTER TABLE authz.school_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE authz.school_roles FORCE ROW LEVEL SECURITY;
ALTER TABLE authz.role_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE authz.role_permissions FORCE ROW LEVEL SECURITY;
ALTER TABLE tenancy.membership_role_assignments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenancy.membership_role_assignments FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.platform_operators ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.platform_operators FORCE ROW LEVEL SECURITY;

CREATE POLICY permission_catalog_read ON authz.permission_catalog
    FOR SELECT TO schoolos_runtime USING (active);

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

CREATE POLICY role_permissions_read ON authz.role_permissions
    FOR SELECT TO schoolos_runtime USING (
        EXISTS (
            SELECT 1 FROM authz.school_roles r
            WHERE r.school_id = role_permissions.school_id
              AND r.id = role_permissions.role_id
              AND r.revoked_at IS NULL
        )
    );

CREATE POLICY membership_role_assignments_read ON tenancy.membership_role_assignments
    FOR SELECT TO schoolos_runtime USING (
        revoked_at IS NULL
        AND EXISTS (
            SELECT 1 FROM tenancy.memberships m
            WHERE m.school_id = membership_role_assignments.school_id
              AND m.user_id = membership_role_assignments.user_id
              AND m.status = 'active'
        )
        AND (
            user_id = nullif(current_setting('app.actor_id', true), '')::uuid
            OR user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
            OR (
                school_id = nullif(current_setting('app.school_id', true), '')::uuid
                AND EXISTS (
                    SELECT 1 FROM tenancy.memberships m
                    WHERE m.school_id = membership_role_assignments.school_id
                      AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
                      AND m.status = 'active'
                )
            )
        )
    );

DROP POLICY membership_read ON tenancy.memberships;
CREATE POLICY membership_read ON tenancy.memberships
    FOR SELECT TO schoolos_runtime USING (
        user_id = coalesce(
            nullif(current_setting('app.actor_id', true), '')::uuid,
            nullif(current_setting('app.auth_user_id', true), '')::uuid
        )
        AND (
            nullif(current_setting('app.school_id', true), '') IS NULL
            OR school_id = nullif(current_setting('app.school_id', true), '')::uuid
        )
    );

-- MFA is required by the accepted built-in role policy or by any permission
-- explicitly classified as MFA-required. Enrollment alone does not grant a
-- full session; the HTTP flow remains gated until restricted enrollment exists.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.snapshot_login_challenge_mfa() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.mfa_required :=
        EXISTS (
            SELECT 1 FROM identity.totp_secrets t
            WHERE t.user_id = NEW.user_id
        )
        OR EXISTS (
            SELECT 1
            FROM tenancy.memberships m
            JOIN tenancy.membership_role_assignments a
              ON a.school_id = m.school_id
             AND a.user_id = m.user_id
             AND a.revoked_at IS NULL
            JOIN authz.school_roles r
              ON r.school_id = a.school_id
             AND r.id = a.role_id
             AND r.revoked_at IS NULL
            WHERE m.user_id = NEW.user_id
              AND m.status = 'active'
              AND (
                  r.mfa_required
                  OR EXISTS (
                      SELECT 1
                      FROM authz.role_permissions rp
                      JOIN authz.permission_catalog p
                        ON p.permission_key = rp.permission_key
                      WHERE rp.school_id = r.school_id
                        AND rp.role_id = r.id
                        AND p.active
                        AND p.requires_mfa
                  )
              )
        );
    RETURN NEW;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA authz TO schoolos_runtime;
GRANT SELECT ON authz.permission_catalog, authz.school_roles,
    authz.role_permissions, tenancy.membership_role_assignments
    TO schoolos_runtime;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'schoolos_operator_provisioner') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA identity, audit TO schoolos_operator_provisioner';
        EXECUTE 'GRANT SELECT (id, status, email) ON identity.users TO schoolos_operator_provisioner';
        EXECUTE 'GRANT INSERT (id, status, email, email_verified_at, created_at) ON identity.users TO schoolos_operator_provisioner';
        EXECUTE 'GRANT INSERT (user_id, password_hash, created_at, updated_at) ON identity.password_credentials TO schoolos_operator_provisioner';
        EXECUTE 'GRANT INSERT (user_id, granted_by, granted_at) ON identity.platform_operators TO schoolos_operator_provisioner';
        EXECUTE 'GRANT INSERT (id, actor_user_id, event_type, subject_id, request_id, occurred_at, details) ON audit.identity_events TO schoolos_operator_provisioner';
        EXECUTE 'CREATE POLICY user_operator_provision ON identity.users FOR INSERT TO schoolos_operator_provisioner WITH CHECK (current_setting(''app.auth_flow'', true) = ''operator_provision'' AND status = ''active'' AND email IS NOT NULL AND email_verified_at IS NOT NULL)';
        EXECUTE 'CREATE POLICY password_credential_operator_provision ON identity.password_credentials FOR INSERT TO schoolos_operator_provisioner WITH CHECK (current_setting(''app.auth_flow'', true) = ''operator_provision'' AND user_id = nullif(current_setting(''app.operator_user_id'', true), '''')::uuid)';
        EXECUTE 'CREATE POLICY platform_operator_provision ON identity.platform_operators FOR INSERT TO schoolos_operator_provisioner WITH CHECK (current_setting(''app.auth_flow'', true) = ''operator_provision'' AND granted_by IS NULL)';
        EXECUTE 'CREATE POLICY identity_audit_operator_provision ON audit.identity_events FOR INSERT TO schoolos_operator_provisioner WITH CHECK (current_setting(''app.auth_flow'', true) = ''operator_provision'' AND actor_user_id IS NULL AND event_type = ''identity.platform_operator_provisioned'')';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP POLICY membership_role_assignments_read ON tenancy.membership_role_assignments;
DROP POLICY role_permissions_read ON authz.role_permissions;
DROP POLICY school_roles_read ON authz.school_roles;
DROP POLICY permission_catalog_read ON authz.permission_catalog;
DROP POLICY membership_read ON tenancy.memberships;
CREATE POLICY membership_read ON tenancy.memberships FOR SELECT TO schoolos_runtime
USING (user_id = nullif(current_setting('app.actor_id', true), '')::uuid
    AND (nullif(current_setting('app.school_id', true), '') IS NULL
         OR school_id = nullif(current_setting('app.school_id', true), '')::uuid));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.snapshot_login_challenge_mfa() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.mfa_required := EXISTS (
        SELECT 1 FROM identity.totp_secrets WHERE user_id = NEW.user_id
    );
    RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TABLE identity.platform_operators;
DROP TABLE tenancy.membership_role_assignments;
DROP TABLE authz.role_permissions;
DROP TABLE authz.school_roles;
DROP TABLE authz.permission_catalog;
DROP SCHEMA authz;

ALTER TABLE audit.identity_events
    ALTER COLUMN actor_user_id SET NOT NULL,
    DROP CONSTRAINT identity_events_event_type_check,
    ADD CONSTRAINT identity_events_event_type_check CHECK (event_type IN (
        'identity.user_registered',
        'identity.email_verified',
        'identity.session_created',
        'identity.mfa_enabled',
        'identity.mfa_disabled',
        'identity.recovery_code_used',
        'identity.recovery_codes_generated',
        'identity.password_reset',
        'identity.admin_bootstrapped'
    ));

ALTER TABLE tenancy.memberships
    DROP CONSTRAINT memberships_status_check,
    ADD CONSTRAINT memberships_status_check CHECK (status IN ('active', 'revoked')),
    DROP CONSTRAINT memberships_role_check,
    ADD CONSTRAINT memberships_role_check CHECK (role IN (
        'school_admin', 'academic_officer', 'teacher', 'finance_officer',
        'gate_officer', 'student', 'guardian', 'safeguarding_moderator'
    ));

ALTER TABLE identity.users
    DROP CONSTRAINT users_status_check,
    ADD CONSTRAINT users_status_check CHECK (status IN ('pending', 'active', 'disabled'));

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (3, 4));
UPDATE platform.schema_version SET version = 3;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 3);
