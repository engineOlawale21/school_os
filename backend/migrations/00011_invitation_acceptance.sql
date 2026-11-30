-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (10, 11));
UPDATE platform.schema_version SET version = 11;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 11);

ALTER TABLE identity.invitations
    ADD COLUMN accepted_by_user_id uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    ADD CONSTRAINT invitations_acceptance_actor_check
        CHECK ((accepted_at IS NULL) = (accepted_by_user_id IS NULL));
GRANT UPDATE(accepted_at, accepted_by_user_id) ON identity.invitations TO schoolos_runtime;

CREATE POLICY invitation_acceptance_read ON identity.invitations
    FOR SELECT TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND encode(token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
        AND accepted_at IS NULL AND revoked_at IS NULL
        AND expires_at > clock_timestamp()
    );

CREATE POLICY invitation_acceptance_owner_read ON identity.invitations
    FOR SELECT TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND encode(token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
        AND accepted_at IS NOT NULL
        AND accepted_by_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
    );

CREATE POLICY invitation_acceptance_consume ON identity.invitations
    FOR UPDATE TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND encode(token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
        AND accepted_at IS NULL AND revoked_at IS NULL
        AND expires_at > clock_timestamp()
    ) WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND encode(token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
        AND accepted_at IS NOT NULL
        AND accepted_by_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND revoked_at IS NULL
    );

CREATE POLICY user_invitation_acceptance_read ON identity.users
    FOR SELECT TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND email = nullif(current_setting('app.auth_email', true), '')
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.invited_email = users.email
              AND i.revoked_at IS NULL
              AND (
                  (i.accepted_at IS NULL AND i.expires_at > clock_timestamp())
                  OR (
                      i.accepted_at IS NOT NULL
                      AND i.accepted_by_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
                  )
              )
        )
    );

CREATE POLICY user_invitation_acceptance_insert ON identity.users
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND status = 'active'
        AND email = nullif(current_setting('app.auth_email', true), '')
        AND email_verified_at IS NOT NULL
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.invited_email = users.email
              AND i.accepted_at IS NULL AND i.revoked_at IS NULL
              AND i.expires_at > clock_timestamp()
        )
    );

CREATE POLICY user_invitation_acceptance_activate ON identity.users
    FOR UPDATE TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND email = nullif(current_setting('app.auth_email', true), '')
        AND status = 'pending'
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.invited_email = users.email
              AND i.accepted_at IS NULL AND i.revoked_at IS NULL
              AND i.expires_at > clock_timestamp()
        )
    ) WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND status = 'active' AND email_verified_at IS NOT NULL
    );

CREATE POLICY password_credential_invitation_acceptance ON identity.password_credentials
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM identity.users u
            WHERE u.id = password_credentials.user_id
              AND u.email = nullif(current_setting('app.auth_email', true), '')
              AND u.status = 'active' AND u.email_verified_at IS NOT NULL
        )
    );

CREATE POLICY membership_invitation_acceptance_insert ON tenancy.memberships
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND status = 'active' AND revoked_at IS NULL
        AND school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.school_id = memberships.school_id
              AND i.accepted_by_user_id = memberships.user_id
              AND i.accepted_at IS NOT NULL
        )
    );
GRANT INSERT(school_id, user_id, role, status) ON tenancy.memberships TO schoolos_runtime;

CREATE POLICY membership_role_invitation_acceptance_insert ON tenancy.membership_role_assignments
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND revoked_at IS NULL
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.school_id = membership_role_assignments.school_id
              AND i.role_id = membership_role_assignments.role_id
              AND i.accepted_by_user_id = membership_role_assignments.user_id
              AND i.accepted_at IS NOT NULL
              AND i.inviter_user_id = membership_role_assignments.assigned_by
        )
    );
GRANT INSERT(id, school_id, user_id, role_id, assigned_by)
    ON tenancy.membership_role_assignments TO schoolos_runtime;

CREATE POLICY school_invitation_acceptance_read ON tenancy.schools
    FOR SELECT TO schoolos_runtime USING (
        status = 'active'
        AND current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND id = nullif(current_setting('app.school_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.school_id = schools.id
              AND i.accepted_by_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
              AND i.accepted_at IS NOT NULL
        )
    );

CREATE POLICY school_role_invitation_acceptance_read ON authz.school_roles
    FOR SELECT TO schoolos_runtime USING (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.school_id = school_roles.school_id
              AND i.role_id = school_roles.id
              AND i.accepted_by_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
              AND i.accepted_at IS NOT NULL
        )
    );

CREATE POLICY identity_audit_invitation_acceptance ON audit.identity_events
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'invitation_acceptance'
        AND actor_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND event_type = 'identity.invitation_accepted'
        AND EXISTS (
            SELECT 1 FROM identity.invitations i
            WHERE i.id = identity_events.subject_id
              AND encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
              AND i.accepted_by_user_id = identity_events.actor_user_id
              AND i.accepted_at IS NOT NULL
        )
    );

DROP POLICY user_email_activate ON identity.users;
CREATE POLICY user_email_activate ON identity.users FOR UPDATE TO schoolos_runtime
    USING (
        (
            id = nullif(current_setting('app.auth_user_id', true), '')::uuid
            AND current_setting('app.auth_flow', true) = 'verify_email'
            AND status = 'pending'
            AND EXISTS (
                SELECT 1 FROM identity.email_verifications v
                WHERE v.user_id = users.id
                  AND encode(v.token_hash, 'hex') = current_setting('app.verification_token_hash', true)
                  AND v.consumed_at IS NOT NULL
            )
        ) OR (
            id = nullif(current_setting('app.auth_user_id', true), '')::uuid
            AND email = nullif(current_setting('app.auth_email', true), '')
            AND current_setting('app.auth_flow', true) = 'invitation_acceptance'
            AND status = 'pending'
            AND EXISTS (
                SELECT 1 FROM identity.invitations i
                WHERE encode(i.token_hash, 'hex') = current_setting('app.invitation_token_hash', true)
                  AND i.invited_email = users.email
                  AND i.accepted_at IS NULL AND i.revoked_at IS NULL
                  AND i.expires_at > clock_timestamp()
            )
        )
    ) WITH CHECK (
        id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) IN ('verify_email', 'invitation_acceptance')
        AND status = 'active' AND email_verified_at IS NOT NULL
    );

GRANT INSERT(id, status, email, email_verified_at, created_at)
    ON identity.users TO schoolos_runtime;

ALTER TABLE identity.auth_rate_limits
    DROP CONSTRAINT auth_rate_limits_action_check,
    ADD CONSTRAINT auth_rate_limits_action_check
        CHECK (action IN ('signup', 'login', 'verify_email', 'totp', 'recovery', 'invitation'));
DROP POLICY auth_rate_limit_access ON identity.auth_rate_limits;
CREATE POLICY auth_rate_limit_access ON identity.auth_rate_limits FOR ALL TO schoolos_runtime
    USING (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
        OR (action = 'invitation' AND current_setting('app.auth_flow', true) = 'invitation_acceptance')
    ) WITH CHECK (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
        OR (action = 'invitation' AND current_setting('app.auth_flow', true) = 'invitation_acceptance')
    );

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF current_database() !~ '_test$' THEN
        RAISE EXCEPTION 'invitation acceptance Down migration requires a disposable _test database';
    END IF;
END;
$$;
-- +goose StatementEnd

DROP POLICY auth_rate_limit_access ON identity.auth_rate_limits;
CREATE POLICY auth_rate_limit_access ON identity.auth_rate_limits FOR ALL TO schoolos_runtime
    USING (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
    ) WITH CHECK (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
    );
ALTER TABLE identity.auth_rate_limits
    DROP CONSTRAINT auth_rate_limits_action_check,
    ADD CONSTRAINT auth_rate_limits_action_check
        CHECK (action IN ('signup', 'login', 'verify_email', 'totp', 'recovery'));

DROP POLICY identity_audit_invitation_acceptance ON audit.identity_events;
DROP POLICY user_email_activate ON identity.users;
CREATE POLICY user_email_activate ON identity.users FOR UPDATE TO schoolos_runtime
    USING (
        id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) = 'verify_email'
        AND status = 'pending'
        AND EXISTS (
            SELECT 1 FROM identity.email_verifications v
            WHERE v.user_id = users.id
              AND encode(v.token_hash, 'hex') = current_setting('app.verification_token_hash', true)
              AND v.consumed_at IS NOT NULL
        )
    ) WITH CHECK (
        id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND status = 'active' AND email_verified_at IS NOT NULL
    );
REVOKE INSERT(id, status, email, email_verified_at, created_at)
    ON identity.users FROM schoolos_runtime;
DROP POLICY school_role_invitation_acceptance_read ON authz.school_roles;
DROP POLICY school_invitation_acceptance_read ON tenancy.schools;
DROP POLICY membership_role_invitation_acceptance_insert ON tenancy.membership_role_assignments;
REVOKE INSERT(id, school_id, user_id, role_id, assigned_by)
    ON tenancy.membership_role_assignments FROM schoolos_runtime;
DROP POLICY membership_invitation_acceptance_insert ON tenancy.memberships;
REVOKE INSERT(school_id, user_id, role, status) ON tenancy.memberships FROM schoolos_runtime;
DROP POLICY password_credential_invitation_acceptance ON identity.password_credentials;
DROP POLICY user_invitation_acceptance_activate ON identity.users;
DROP POLICY user_invitation_acceptance_insert ON identity.users;
DROP POLICY user_invitation_acceptance_read ON identity.users;
DROP POLICY invitation_acceptance_consume ON identity.invitations;
DROP POLICY invitation_acceptance_owner_read ON identity.invitations;
DROP POLICY invitation_acceptance_read ON identity.invitations;
REVOKE UPDATE(accepted_at, accepted_by_user_id) ON identity.invitations FROM schoolos_runtime;
ALTER TABLE identity.invitations
    DROP CONSTRAINT invitations_acceptance_actor_check,
    DROP COLUMN accepted_by_user_id;

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (10, 11));
UPDATE platform.schema_version SET version = 10;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 10);
