-- +goose Up
-- Additive identity/auth schema for the staged service. This does not enable
-- HTTP routes or grant the runtime role access to operator bootstrap state.

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (2, 3));
UPDATE platform.schema_version SET version = 3;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 3);

ALTER TABLE identity.users
    DROP CONSTRAINT users_status_check,
    ADD CONSTRAINT users_status_check CHECK (status IN ('pending', 'active', 'disabled')),
    ADD COLUMN email text,
    ADD COLUMN email_verified_at timestamptz,
    ADD CONSTRAINT users_email_normalized CHECK (
        email IS NULL OR (
            email = lower(btrim(email))
            AND length(email) BETWEEN 3 AND 254
            AND position('@' IN email) > 1
            AND position('@' IN email) < length(email)
            AND length(email) - length(replace(email, '@', '')) = 1
        )
    ),
    ADD CONSTRAINT users_email_verification_consistent CHECK (
        email_verified_at IS NULL OR email IS NOT NULL
    );
CREATE UNIQUE INDEX users_email_unique ON identity.users(email) WHERE email IS NOT NULL;

CREATE TABLE identity.password_credentials (
    user_id uuid PRIMARY KEY REFERENCES identity.users(id) ON DELETE RESTRICT,
    password_hash text NOT NULL CHECK (
        length(password_hash) BETWEEN 50 AND 512
        AND password_hash LIKE '$argon2id$v=19$m=%'
    ),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at)
);

CREATE TABLE identity.email_verifications (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    CHECK (expires_at > created_at),
    CHECK (consumed_at IS NULL OR consumed_at BETWEEN created_at AND expires_at)
);
CREATE UNIQUE INDEX email_verifications_one_pending
    ON identity.email_verifications(user_id) WHERE consumed_at IS NULL;
CREATE INDEX email_verifications_expiry_idx ON identity.email_verifications(expires_at);

CREATE TABLE identity.login_challenges (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    password_verified_at timestamptz,
    mfa_required boolean NOT NULL DEFAULT false,
    mfa_verified_at timestamptz,
    failed_attempts smallint NOT NULL DEFAULT 0 CHECK (failed_attempts BETWEEN 0 AND 10),
    consumed_at timestamptz,
    CHECK (expires_at > created_at),
    CHECK (
        password_verified_at IS NULL
        OR password_verified_at BETWEEN created_at AND expires_at
    ),
    CHECK (
        mfa_verified_at IS NULL OR (
            mfa_required
            AND password_verified_at IS NOT NULL
            AND mfa_verified_at BETWEEN password_verified_at AND expires_at
        )
    ),
    CHECK (
        consumed_at IS NULL OR (
            consumed_at BETWEEN created_at AND expires_at
            AND (password_verified_at IS NULL OR consumed_at >= password_verified_at)
            AND (
                NOT mfa_required
                OR (password_verified_at IS NOT NULL AND mfa_verified_at IS NOT NULL)
            )
        )
    )
);
CREATE INDEX login_challenges_expiry_idx ON identity.login_challenges(expires_at);

CREATE TABLE identity.totp_secrets (
    user_id uuid PRIMARY KEY REFERENCES identity.users(id) ON DELETE RESTRICT,
    secret_ciphertext bytea NOT NULL CHECK (octet_length(secret_ciphertext) >= 16),
    enabled_at timestamptz NOT NULL DEFAULT now(),
    last_accepted_counter bigint NOT NULL DEFAULT -1 CHECK (last_accepted_counter >= -1)
);

CREATE TABLE identity.totp_enrollments (
    user_id uuid PRIMARY KEY REFERENCES identity.users(id) ON DELETE RESTRICT,
    secret_ciphertext bytea NOT NULL CHECK (octet_length(secret_ciphertext) >= 16),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CHECK (expires_at > created_at)
);
CREATE INDEX totp_enrollments_expiry_idx ON identity.totp_enrollments(expires_at);

CREATE TABLE identity.recovery_codes (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    code_hash bytea NOT NULL UNIQUE CHECK (octet_length(code_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    consumed_at timestamptz,
    CHECK (consumed_at IS NULL OR consumed_at >= created_at)
);
CREATE INDEX recovery_codes_user_idx ON identity.recovery_codes(user_id);

CREATE TABLE identity.email_outbox (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    recipient text NOT NULL CHECK (length(recipient) BETWEEN 3 AND 254),
    template text NOT NULL CHECK (template = 'identity.email_verification'),
    payload_ciphertext bytea NOT NULL CHECK (octet_length(payload_ciphertext) >= 29),
    idempotency_key text NOT NULL UNIQUE CHECK (length(idempotency_key) BETWEEN 1 AND 200),
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'leased', 'sent', 'failed')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 10),
    available_at timestamptz NOT NULL DEFAULT now(),
    lease_owner text,
    lease_expires_at timestamptz,
    sent_at timestamptz,
    last_error text CHECK (last_error IS NULL OR length(last_error) <= 1024),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (updated_at >= created_at),
    CHECK (
        (status = 'queued' AND lease_owner IS NULL AND lease_expires_at IS NULL AND sent_at IS NULL AND attempts < 10)
        OR
        (status = 'leased' AND lease_owner IS NOT NULL AND length(lease_owner) BETWEEN 1 AND 128
            AND lease_expires_at IS NOT NULL AND lease_expires_at > updated_at AND sent_at IS NULL)
        OR
        (status = 'sent' AND lease_owner IS NULL AND lease_expires_at IS NULL
            AND sent_at IS NOT NULL AND sent_at >= created_at)
        OR
        (status = 'failed' AND lease_owner IS NULL AND lease_expires_at IS NULL AND sent_at IS NULL)
    )
);
CREATE INDEX email_outbox_claim_idx
    ON identity.email_outbox(status, available_at, lease_expires_at, created_at, id)
    WHERE status IN ('queued', 'leased');

CREATE TABLE identity.auth_rate_limits (
    key_hash bytea NOT NULL CHECK (octet_length(key_hash) = 32),
    action text NOT NULL CHECK (action IN ('signup', 'login', 'verify_email', 'totp', 'recovery')),
    window_started_at timestamptz NOT NULL,
    attempts integer NOT NULL CHECK (attempts BETWEEN 0 AND 100000),
    blocked_until timestamptz,
    PRIMARY KEY (key_hash, action),
    CHECK (blocked_until IS NULL OR blocked_until >= window_started_at)
);
CREATE INDEX auth_rate_limits_cleanup_idx ON identity.auth_rate_limits(window_started_at);

-- This state is intentionally not granted to schoolos_runtime. Bootstrap remains
-- inaccessible until a separately reviewed operational flow is implemented.
CREATE TABLE identity.bootstrap_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    completed_at timestamptz,
    user_id uuid REFERENCES identity.users(id) ON DELETE RESTRICT,
    CHECK ((completed_at IS NULL) = (user_id IS NULL))
);
INSERT INTO identity.bootstrap_state(singleton) VALUES (true);

CREATE TABLE audit.identity_events (
    id uuid PRIMARY KEY,
    actor_user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    event_type text NOT NULL CHECK (event_type IN (
        'identity.user_registered',
        'identity.email_verified',
        'identity.session_created',
        'identity.mfa_enabled',
        'identity.mfa_disabled',
        'identity.recovery_code_used',
        'identity.recovery_codes_generated',
        'identity.password_reset',
        'identity.admin_bootstrapped'
    )),
    subject_id uuid NOT NULL,
    request_id text NOT NULL CHECK (length(request_id) BETWEEN 0 AND 64),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    details jsonb NOT NULL DEFAULT '{}'::jsonb
        CHECK (jsonb_typeof(details) = 'object' AND octet_length(details::text) <= 2048)
);
CREATE INDEX identity_events_actor_time_idx
    ON audit.identity_events(actor_user_id, occurred_at);

-- A challenge snapshots MFA enrollment when it is created. Consumption then
-- requires a recorded password check and, when applicable, a recorded TOTP
-- check. This leaves an MFA-pending challenge usable by a repaired MFA flow and
-- prevents the staged password path from consuming it and issuing a session.
-- +goose StatementBegin
CREATE FUNCTION identity.snapshot_login_challenge_mfa() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.mfa_required := EXISTS (
        SELECT 1 FROM identity.totp_secrets WHERE user_id = NEW.user_id
    );
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER login_challenge_mfa_snapshot
    BEFORE INSERT ON identity.login_challenges
    FOR EACH ROW EXECUTE FUNCTION identity.snapshot_login_challenge_mfa();

-- +goose StatementBegin
CREATE FUNCTION identity.touch_email_outbox_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := clock_timestamp();
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER email_outbox_updated_at
    BEFORE UPDATE ON identity.email_outbox
    FOR EACH ROW EXECUTE FUNCTION identity.touch_email_outbox_updated_at();

ALTER TABLE identity.password_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.password_credentials FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.email_verifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.email_verifications FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.login_challenges ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.login_challenges FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.totp_secrets ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.totp_secrets FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.totp_enrollments ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.totp_enrollments FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.recovery_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.recovery_codes FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.email_outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.email_outbox FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.auth_rate_limits ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.auth_rate_limits FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.bootstrap_state ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.bootstrap_state FORCE ROW LEVEL SECURITY;
ALTER TABLE audit.identity_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.identity_events FORCE ROW LEVEL SECURITY;

CREATE POLICY user_auth_lookup ON identity.users FOR SELECT TO schoolos_runtime
    USING (
        current_setting('app.auth_flow', true) IN ('login', 'recovery')
        AND email = nullif(current_setting('app.auth_email', true), '')
    );
CREATE POLICY user_verify_email_read ON identity.users FOR SELECT TO schoolos_runtime
    USING (
        id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) = 'verify_email'
        AND EXISTS (
            SELECT 1 FROM identity.email_verifications v
            WHERE v.user_id = users.id
              AND encode(v.token_hash, 'hex') = current_setting('app.verification_token_hash', true)
              AND v.consumed_at IS NOT NULL
        )
    );
CREATE POLICY user_signup ON identity.users FOR INSERT TO schoolos_runtime
    WITH CHECK (
        current_setting('app.auth_flow', true) = 'signup'
        AND status = 'pending'
        AND email IS NOT NULL
        AND email_verified_at IS NULL
    );
CREATE POLICY user_signup_read ON identity.users FOR SELECT TO schoolos_runtime
    USING (
        current_setting('app.auth_flow', true) = 'signup'
        AND email = nullif(current_setting('app.auth_email', true), '')
    );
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
    )
    WITH CHECK (
        id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND status = 'active'
        AND email_verified_at IS NOT NULL
    );

CREATE POLICY password_credential_read ON identity.password_credentials FOR SELECT TO schoolos_runtime
    USING (
        user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        OR EXISTS (
            SELECT 1 FROM identity.users u
            WHERE u.id = password_credentials.user_id
              AND u.email = nullif(current_setting('app.auth_email', true), '')
              AND current_setting('app.auth_flow', true) IN ('login', 'recovery')
        )
        OR EXISTS (
            SELECT 1 FROM identity.login_challenges c
            WHERE c.user_id = password_credentials.user_id
              AND encode(c.token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
        )
    );
CREATE POLICY password_credential_signup ON identity.password_credentials FOR INSERT TO schoolos_runtime
    WITH CHECK (
        current_setting('app.auth_flow', true) = 'signup'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
    );
CREATE POLICY password_credential_recovery ON identity.password_credentials FOR UPDATE TO schoolos_runtime
    USING (
        current_setting('app.auth_flow', true) = 'recovery'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
    )
    WITH CHECK (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid);

CREATE POLICY verification_read ON identity.email_verifications FOR SELECT TO schoolos_runtime
    USING (
        user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        OR encode(token_hash, 'hex') = current_setting('app.verification_token_hash', true)
    );
CREATE POLICY verification_signup ON identity.email_verifications FOR INSERT TO schoolos_runtime
    WITH CHECK (
        current_setting('app.auth_flow', true) = 'signup'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
    );
CREATE POLICY verification_consume ON identity.email_verifications FOR UPDATE TO schoolos_runtime
    USING (
        encode(token_hash, 'hex') = current_setting('app.verification_token_hash', true)
        AND consumed_at IS NULL
        AND expires_at > clock_timestamp()
    )
    WITH CHECK (consumed_at IS NOT NULL);

CREATE POLICY login_challenge_read ON identity.login_challenges FOR SELECT TO schoolos_runtime
    USING (
        user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        OR (
            encode(token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
            AND failed_attempts < 10
        )
    );
CREATE POLICY login_challenge_insert ON identity.login_challenges FOR INSERT TO schoolos_runtime
    WITH CHECK (
        current_setting('app.auth_flow', true) = 'login'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
    );
CREATE POLICY login_challenge_update ON identity.login_challenges FOR UPDATE TO schoolos_runtime
    USING (
        encode(token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
        AND consumed_at IS NULL
        AND expires_at > clock_timestamp()
        AND failed_attempts < 10
    )
    WITH CHECK (
        encode(token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
        AND failed_attempts BETWEEN 0 AND 10
    );
CREATE POLICY user_login_challenge_read ON identity.users FOR SELECT TO schoolos_runtime
    USING (EXISTS (
        SELECT 1 FROM identity.login_challenges c
        WHERE c.user_id = users.id
          AND encode(c.token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
    ));

CREATE POLICY totp_secret_owner ON identity.totp_secrets FOR ALL TO schoolos_runtime
    USING (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid)
    WITH CHECK (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid);
CREATE POLICY totp_secret_login_read ON identity.totp_secrets FOR SELECT TO schoolos_runtime
    USING (EXISTS (
        SELECT 1 FROM identity.login_challenges c
        WHERE c.user_id = totp_secrets.user_id
          AND encode(c.token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
          AND c.consumed_at IS NULL
          AND c.expires_at > clock_timestamp()
    ));
CREATE POLICY totp_enrollment_owner ON identity.totp_enrollments FOR ALL TO schoolos_runtime
    USING (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid)
    WITH CHECK (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid);
CREATE POLICY recovery_code_owner ON identity.recovery_codes FOR ALL TO schoolos_runtime
    USING (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid)
    WITH CHECK (user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid);

CREATE POLICY outbox_enqueue ON identity.email_outbox FOR INSERT TO schoolos_runtime
    WITH CHECK (
        current_setting('app.auth_flow', true) = 'signup'
        AND user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND recipient = nullif(current_setting('app.auth_email', true), '')
        AND template = 'identity.email_verification'
        AND status = 'queued'
        AND attempts = 0
    );

CREATE POLICY auth_rate_limit_access ON identity.auth_rate_limits FOR ALL TO schoolos_runtime
    USING (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
    )
    WITH CHECK (
        (action = 'signup' AND current_setting('app.auth_flow', true) = 'signup')
        OR (action = 'login' AND current_setting('app.auth_flow', true) = 'login')
        OR (action = 'verify_email' AND current_setting('app.auth_flow', true) = 'verify_email')
        OR (action = 'totp' AND current_setting('app.auth_flow', true) = 'totp')
        OR (action = 'recovery' AND current_setting('app.auth_flow', true) = 'recovery')
    );

CREATE POLICY identity_audit_append ON audit.identity_events FOR INSERT TO schoolos_runtime
    WITH CHECK (
        actor_user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        OR EXISTS (
            SELECT 1 FROM identity.login_challenges c
            WHERE c.user_id = identity_events.actor_user_id
              AND encode(c.token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
              AND c.consumed_at IS NOT NULL
              AND (NOT c.mfa_required OR (
                  c.password_verified_at IS NOT NULL AND c.mfa_verified_at IS NOT NULL
              ))
        )
    );

CREATE POLICY session_create_verified_challenge ON identity.sessions FOR INSERT TO schoolos_runtime
    WITH CHECK (EXISTS (
        SELECT 1 FROM identity.login_challenges c
        WHERE c.user_id = sessions.user_id
          AND encode(c.token_hash, 'hex') = current_setting('app.login_challenge_hash', true)
          AND c.consumed_at IS NOT NULL
          AND (NOT c.mfa_required OR (
              c.password_verified_at IS NOT NULL AND c.mfa_verified_at IS NOT NULL
          ))
    ) AND EXISTS (
        SELECT 1 FROM identity.users u
        WHERE u.id = sessions.user_id AND u.status = 'active'
    ));
CREATE POLICY session_revoke_all ON identity.sessions FOR UPDATE TO schoolos_runtime
    USING (
        user_id = nullif(current_setting('app.actor_id', true), '')::uuid
        OR (
            user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
            AND current_setting('app.auth_flow', true) IN ('revoke_sessions', 'recovery')
        )
    )
    WITH CHECK (
        revoked_at IS NOT NULL
        AND (
            user_id = nullif(current_setting('app.actor_id', true), '')::uuid
            OR user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        )
    );
CREATE POLICY session_recovery_read ON identity.sessions FOR SELECT TO schoolos_runtime
    USING (
        user_id = nullif(current_setting('app.auth_user_id', true), '')::uuid
        AND current_setting('app.auth_flow', true) = 'recovery'
    );

-- API enqueue-only permissions. In particular, the runtime role has no outbox
-- SELECT or UPDATE grant. A separately provisioned worker role may be given
-- narrow access when it exists before this migration is applied.
REVOKE ALL ON identity.email_outbox FROM PUBLIC, schoolos_runtime;
GRANT INSERT ON identity.email_outbox TO schoolos_runtime;
REVOKE ALL ON identity.bootstrap_state FROM PUBLIC, schoolos_runtime;

GRANT INSERT ON identity.users, identity.password_credentials, identity.email_verifications,
    identity.login_challenges, identity.totp_enrollments, identity.totp_secrets,
    identity.recovery_codes, identity.auth_rate_limits, audit.identity_events TO schoolos_runtime;
GRANT SELECT ON identity.password_credentials, identity.email_verifications,
    identity.login_challenges, identity.totp_secrets, identity.totp_enrollments,
    identity.recovery_codes, identity.auth_rate_limits TO schoolos_runtime;
GRANT UPDATE(password_hash, updated_at) ON identity.password_credentials TO schoolos_runtime;
GRANT UPDATE(consumed_at) ON identity.email_verifications, identity.login_challenges,
    identity.recovery_codes TO schoolos_runtime;
GRANT UPDATE(failed_attempts, password_verified_at, mfa_verified_at)
    ON identity.login_challenges TO schoolos_runtime;
GRANT UPDATE(status, email_verified_at) ON identity.users TO schoolos_runtime;
GRANT UPDATE(secret_ciphertext, enabled_at, last_accepted_counter)
    ON identity.totp_secrets TO schoolos_runtime;
GRANT UPDATE(secret_ciphertext, expires_at) ON identity.totp_enrollments TO schoolos_runtime;
GRANT UPDATE(attempts, window_started_at, blocked_until)
    ON identity.auth_rate_limits TO schoolos_runtime;
GRANT DELETE ON identity.totp_secrets, identity.totp_enrollments,
    identity.recovery_codes TO schoolos_runtime;
GRANT INSERT ON identity.sessions TO schoolos_runtime;
GRANT UPDATE(revoked_at) ON identity.sessions TO schoolos_runtime;

-- Do not create a worker role or change existing login-role provisioning here.
-- If an independently provisioned NOLOGIN worker role already exists, grant
-- only the columns and rows required for claiming and completing deliveries.
-- The administrator remains responsible for granting that role schema USAGE.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'schoolos_worker') THEN
        IF EXISTS (
            SELECT 1 FROM pg_roles
            WHERE rolname = 'schoolos_worker'
              AND (rolcanlogin OR rolsuper OR rolbypassrls OR rolcreatedb OR rolcreaterole)
        ) THEN
            RAISE EXCEPTION 'schoolos_worker must be a restricted NOLOGIN role';
        END IF;
        IF pg_has_role('schoolos_worker', 'schoolos_runtime', 'MEMBER') THEN
            RAISE EXCEPTION 'schoolos_worker must not inherit schoolos_runtime privileges';
        END IF;
        IF EXISTS (
            SELECT 1
            FROM pg_class c
            JOIN pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname IN ('identity', 'audit', 'platform')
              AND pg_has_role('schoolos_worker', c.relowner, 'MEMBER')
        ) THEN
            RAISE EXCEPTION 'schoolos_worker must not inherit application object ownership';
        END IF;
        EXECUTE 'GRANT USAGE ON SCHEMA identity, platform TO schoolos_worker';
        EXECUTE 'GRANT SELECT ON platform.schema_version TO schoolos_worker';
        EXECUTE 'CREATE POLICY email_outbox_worker_read ON identity.email_outbox
            FOR SELECT TO schoolos_worker USING (
                (status = ''queued'' AND available_at <= clock_timestamp())
                OR (status = ''leased'' AND (
                    lease_expires_at <= clock_timestamp()
                    OR lease_owner = current_setting(''app.worker_id'', true)
                ))
            )';
        EXECUTE 'CREATE POLICY email_outbox_worker_update ON identity.email_outbox
            FOR UPDATE TO schoolos_worker
            USING (
                (status = ''queued'' AND available_at <= clock_timestamp())
                OR (status = ''leased'' AND (
                    lease_expires_at <= clock_timestamp()
                    OR lease_owner = current_setting(''app.worker_id'', true)
                ))
            )
            WITH CHECK (
                status IN (''queued'', ''leased'', ''sent'', ''failed'')
                AND (status <> ''leased'' OR
                    lease_owner = current_setting(''app.worker_id'', true))
            )';
        EXECUTE 'GRANT SELECT (id, user_id, recipient, template, payload_ciphertext,
            idempotency_key, status, attempts, available_at, lease_owner,
            lease_expires_at, sent_at, last_error, created_at, updated_at)
            ON identity.email_outbox TO schoolos_worker';
        EXECUTE 'GRANT UPDATE (status, attempts, available_at, lease_owner,
            lease_expires_at, sent_at, last_error)
            ON identity.email_outbox TO schoolos_worker';
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Direct Goose callers receive the same disposable-database boundary as the
-- application migrator. This migration's Down is destructive and never a
-- production recovery mechanism.
-- +goose StatementBegin
DO $$
BEGIN
    IF current_database() !~ '_test$' THEN
        RAISE EXCEPTION 'identity/auth Down migration requires a disposable _test database';
    END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS email_outbox_worker_update ON identity.email_outbox;
DROP POLICY IF EXISTS email_outbox_worker_read ON identity.email_outbox;
DROP POLICY session_revoke_all ON identity.sessions;
DROP POLICY session_recovery_read ON identity.sessions;
DROP POLICY session_create_verified_challenge ON identity.sessions;
DROP POLICY identity_audit_append ON audit.identity_events;
DROP POLICY auth_rate_limit_access ON identity.auth_rate_limits;
DROP POLICY outbox_enqueue ON identity.email_outbox;
DROP POLICY recovery_code_owner ON identity.recovery_codes;
DROP POLICY totp_enrollment_owner ON identity.totp_enrollments;
DROP POLICY totp_secret_login_read ON identity.totp_secrets;
DROP POLICY totp_secret_owner ON identity.totp_secrets;
DROP POLICY login_challenge_update ON identity.login_challenges;
DROP POLICY login_challenge_insert ON identity.login_challenges;
DROP POLICY login_challenge_read ON identity.login_challenges;
DROP POLICY verification_consume ON identity.email_verifications;
DROP POLICY verification_signup ON identity.email_verifications;
DROP POLICY verification_read ON identity.email_verifications;
DROP POLICY password_credential_recovery ON identity.password_credentials;
DROP POLICY password_credential_signup ON identity.password_credentials;
DROP POLICY password_credential_read ON identity.password_credentials;
DROP POLICY user_login_challenge_read ON identity.users;
DROP POLICY user_email_activate ON identity.users;
DROP POLICY user_verify_email_read ON identity.users;
DROP POLICY user_signup_read ON identity.users;
DROP POLICY user_signup ON identity.users;
DROP POLICY user_auth_lookup ON identity.users;

DROP TRIGGER email_outbox_updated_at ON identity.email_outbox;
DROP TRIGGER login_challenge_mfa_snapshot ON identity.login_challenges;
DROP FUNCTION identity.touch_email_outbox_updated_at();
DROP FUNCTION identity.snapshot_login_challenge_mfa();

REVOKE INSERT ON identity.users FROM schoolos_runtime;
REVOKE UPDATE(status, email_verified_at) ON identity.users FROM schoolos_runtime;
REVOKE INSERT ON identity.sessions FROM schoolos_runtime;
DROP TABLE audit.identity_events;
DROP TABLE identity.bootstrap_state;
DROP TABLE identity.auth_rate_limits;
DROP TABLE identity.email_outbox;
DROP TABLE identity.recovery_codes;
DROP TABLE identity.totp_enrollments;
DROP TABLE identity.totp_secrets;
DROP TABLE identity.login_challenges;
DROP TABLE identity.email_verifications;
DROP TABLE identity.password_credentials;

DROP INDEX identity.users_email_unique;
ALTER TABLE identity.users
    DROP CONSTRAINT users_email_verification_consistent,
    DROP CONSTRAINT users_email_normalized,
    DROP COLUMN email_verified_at,
    DROP COLUMN email;
UPDATE identity.users SET status = 'disabled' WHERE status = 'pending';
ALTER TABLE identity.users
    DROP CONSTRAINT users_status_check,
    ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'disabled'));

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (2, 3));
UPDATE platform.schema_version SET version = 2;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 2);
