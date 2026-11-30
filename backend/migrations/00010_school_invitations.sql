-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (9, 10));
UPDATE platform.schema_version SET version = 10;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 10);

ALTER TABLE identity.email_outbox
    ALTER COLUMN user_id DROP NOT NULL,
    DROP CONSTRAINT email_outbox_template_check,
    ADD CONSTRAINT email_outbox_template_check
        CHECK (template IN ('identity.email_verification', 'identity.membership_invitation'));

CREATE TABLE identity.invitations (
    id uuid PRIMARY KEY,
    school_id uuid NOT NULL REFERENCES tenancy.schools(id) ON DELETE RESTRICT,
    role_id uuid NOT NULL,
    invited_email text NOT NULL CHECK (
        invited_email = lower(btrim(invited_email))
        AND length(invited_email) BETWEEN 3 AND 254
        AND position('@' IN invited_email) > 1
        AND position('@' IN invited_email) < length(invited_email)
        AND length(invited_email) - length(replace(invited_email, '@', '')) = 1
    ),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    inviter_user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    delivery_key text NOT NULL UNIQUE CHECK (length(delivery_key) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    revoked_at timestamptz,
    revoked_by uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    FOREIGN KEY (school_id, role_id)
        REFERENCES authz.school_roles(school_id, id) ON DELETE RESTRICT,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '72 hours'),
    CHECK (accepted_at IS NULL OR accepted_at BETWEEN created_at AND expires_at),
    CHECK (revoked_at IS NULL OR revoked_at >= created_at),
    CHECK ((revoked_at IS NULL) = (revoked_by IS NULL)),
    CHECK (accepted_at IS NULL OR revoked_at IS NULL)
);
CREATE INDEX invitations_school_created_idx
    ON identity.invitations(school_id, created_at DESC, id);
CREATE INDEX invitations_pending_expiry_idx
    ON identity.invitations(expires_at)
    WHERE accepted_at IS NULL AND revoked_at IS NULL;

ALTER TABLE identity.invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.invitations FORCE ROW LEVEL SECURITY;

CREATE POLICY invitation_school_read ON identity.invitations
    FOR SELECT TO schoolos_runtime USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND EXISTS (
            SELECT 1 FROM tenancy.memberships m
            WHERE m.school_id = invitations.school_id
              AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid
              AND m.status = 'active'
        )
    );

CREATE POLICY invitation_create ON identity.invitations
    FOR INSERT TO schoolos_runtime WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND inviter_user_id = nullif(current_setting('app.actor_id', true), '')::uuid
        AND current_setting('app.authz_school_membership_invite', true) = 'true'
        AND accepted_at IS NULL
        AND revoked_at IS NULL
        AND expires_at > clock_timestamp()
        AND expires_at <= clock_timestamp() + interval '72 hours'
    );

CREATE POLICY invitation_revoke ON identity.invitations
    FOR UPDATE TO schoolos_runtime
    USING (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND current_setting('app.authz_school_membership_invite', true) = 'true'
        AND accepted_at IS NULL
        AND revoked_at IS NULL
    )
    WITH CHECK (
        school_id = nullif(current_setting('app.school_id', true), '')::uuid
        AND current_setting('app.authz_school_membership_invite', true) = 'true'
        AND accepted_at IS NULL
        AND revoked_at IS NOT NULL
        AND revoked_by = nullif(current_setting('app.actor_id', true), '')::uuid
    );

DROP POLICY outbox_enqueue ON identity.email_outbox;
CREATE POLICY outbox_enqueue ON identity.email_outbox
    FOR INSERT TO schoolos_runtime WITH CHECK (
        status = 'queued'
        AND attempts = 0
        AND (
            (
                current_setting('app.auth_flow', true) = 'signup'
                AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
                AND recipient = nullif(current_setting('app.auth_email', true), '')
                AND template = 'identity.email_verification'
            )
            OR
            (
                current_setting('app.auth_flow', true) = 'invitation_management'
                AND user_id = nullif(current_setting('app.actor_id', true), '')::uuid
                AND recipient = nullif(current_setting('app.auth_email', true), '')
                AND template = 'identity.membership_invitation'
                AND EXISTS (
                    SELECT 1 FROM identity.invitations i
                    WHERE i.delivery_key = email_outbox.idempotency_key
                      AND i.inviter_user_id = nullif(current_setting('app.actor_id', true), '')::uuid
                      AND i.invited_email = email_outbox.recipient
                      AND i.school_id = nullif(current_setting('app.school_id', true), '')::uuid
                )
            )
        )
    );

CREATE POLICY identity_audit_invitation_management ON audit.identity_events
    FOR INSERT TO schoolos_runtime WITH CHECK (
        actor_user_id = nullif(current_setting('app.actor_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) = 'invitation_management'
        AND event_type IN ('identity.invitation_created', 'identity.invitation_revoked')
    );

GRANT SELECT, INSERT ON identity.invitations TO schoolos_runtime;
GRANT UPDATE(revoked_at, revoked_by) ON identity.invitations TO schoolos_runtime;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF current_database() !~ '_test$' THEN
        RAISE EXCEPTION 'invitation Down migration requires a disposable _test database';
    END IF;
END;
$$;
-- +goose StatementEnd

DROP POLICY identity_audit_invitation_management ON audit.identity_events;
DROP POLICY outbox_enqueue ON identity.email_outbox;
CREATE POLICY outbox_enqueue ON identity.email_outbox
    FOR INSERT TO schoolos_runtime WITH CHECK (
        current_setting('app.auth_flow', true) = 'signup'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND recipient = nullif(current_setting('app.auth_email', true), '')
        AND template = 'identity.email_verification'
        AND status = 'queued'
        AND attempts = 0
    );
DROP POLICY invitation_revoke ON identity.invitations;
DROP POLICY invitation_create ON identity.invitations;
DROP POLICY invitation_school_read ON identity.invitations;
REVOKE SELECT, INSERT ON identity.invitations FROM schoolos_runtime;
REVOKE UPDATE(revoked_at, revoked_by) ON identity.invitations FROM schoolos_runtime;
DROP TABLE identity.invitations;

ALTER TABLE identity.email_outbox
    ALTER COLUMN user_id SET NOT NULL,
    DROP CONSTRAINT email_outbox_template_check,
    ADD CONSTRAINT email_outbox_template_check
        CHECK (template = 'identity.email_verification');

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (9, 10));
UPDATE platform.schema_version SET version = 9;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 9);
