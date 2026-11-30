-- +goose Up
CREATE SCHEMA identity;
CREATE SCHEMA tenancy;
CREATE SCHEMA audit;
CREATE SCHEMA platform;

CREATE TABLE platform.schema_version (version integer PRIMARY KEY CHECK (version = 1));
INSERT INTO platform.schema_version VALUES (1);

CREATE TABLE identity.users (
    id uuid PRIMARY KEY,
    status text NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE identity.sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '8 hours'),
    CHECK (revoked_at IS NULL OR revoked_at >= created_at)
);
CREATE INDEX sessions_user_idx ON identity.sessions(user_id);
CREATE INDEX sessions_expiry_idx ON identity.sessions(expires_at);
CREATE TABLE tenancy.schools (
    id uuid PRIMARY KEY,
    display_name text NOT NULL CHECK (length(btrim(display_name)) BETWEEN 1 AND 200),
    timezone text NOT NULL CHECK (length(timezone) BETWEEN 1 AND 100),
    status text NOT NULL CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE tenancy.memberships (
    school_id uuid NOT NULL REFERENCES tenancy.schools(id) ON DELETE RESTRICT,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    role text NOT NULL CHECK (role IN ('school_admin','academic_officer','teacher','finance_officer','gate_officer','student','guardian','safeguarding_moderator')),
    status text NOT NULL CHECK (status IN ('active', 'revoked')),
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    PRIMARY KEY (school_id, user_id),
    CHECK ((status = 'revoked') = (revoked_at IS NOT NULL)),
    CHECK (revoked_at IS NULL OR revoked_at >= created_at)
);
CREATE INDEX memberships_user_idx ON tenancy.memberships(user_id, school_id);
CREATE TABLE audit.events (
    id uuid PRIMARY KEY,
    school_id uuid REFERENCES tenancy.schools(id) ON DELETE RESTRICT,
    actor_user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE RESTRICT,
    event_type text NOT NULL CHECK (event_type = 'identity.session_revoked'),
    subject_id uuid NOT NULL REFERENCES identity.sessions(id) ON DELETE RESTRICT,
    request_id text NOT NULL CHECK (length(request_id) BETWEEN 1 AND 64),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    CHECK (school_id IS NULL),
    UNIQUE (event_type, subject_id)
);
CREATE INDEX audit_school_time_idx ON audit.events(school_id, occurred_at);

ALTER TABLE identity.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.users FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.sessions FORCE ROW LEVEL SECURITY;
ALTER TABLE tenancy.schools ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenancy.schools FORCE ROW LEVEL SECURITY;
ALTER TABLE tenancy.memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenancy.memberships FORCE ROW LEVEL SECURITY;
ALTER TABLE audit.events ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.events FORCE ROW LEVEL SECURITY;

CREATE POLICY session_read ON identity.sessions FOR SELECT TO schoolos_runtime
USING (encode(token_hash, 'hex') = current_setting('app.token_hash', true));
CREATE POLICY session_revoke ON identity.sessions FOR UPDATE TO schoolos_runtime
USING (encode(token_hash, 'hex') = current_setting('app.token_hash', true))
WITH CHECK (encode(token_hash, 'hex') = current_setting('app.token_hash', true) AND revoked_at IS NOT NULL);
CREATE POLICY user_read ON identity.users FOR SELECT TO schoolos_runtime
USING (EXISTS (SELECT 1 FROM identity.sessions s WHERE s.user_id = users.id));
CREATE POLICY membership_read ON tenancy.memberships FOR SELECT TO schoolos_runtime
USING (user_id = nullif(current_setting('app.actor_id', true), '')::uuid
    AND (nullif(current_setting('app.school_id', true), '') IS NULL
         OR school_id = nullif(current_setting('app.school_id', true), '')::uuid));
CREATE POLICY school_read ON tenancy.schools FOR SELECT TO schoolos_runtime
USING (status = 'active' AND EXISTS (
    SELECT 1 FROM tenancy.memberships m
    WHERE m.school_id = schools.id AND m.status = 'active'
      AND m.user_id = nullif(current_setting('app.actor_id', true), '')::uuid));
CREATE POLICY audit_append ON audit.events FOR INSERT TO schoolos_runtime
WITH CHECK (actor_user_id = nullif(current_setting('app.actor_id', true), '')::uuid
    AND school_id IS NULL AND event_type = 'identity.session_revoked'
    AND EXISTS (SELECT 1 FROM identity.sessions s WHERE s.id = subject_id
        AND s.user_id = actor_user_id AND s.revoked_at IS NOT NULL));

REVOKE ALL ON SCHEMA identity, tenancy, audit, platform FROM PUBLIC;
GRANT USAGE ON SCHEMA identity, tenancy, audit, platform TO schoolos_runtime;
GRANT SELECT ON identity.users, identity.sessions, tenancy.schools, tenancy.memberships,
    platform.schema_version TO schoolos_runtime;
-- PostgreSQL row-locking SELECT needs UPDATE privilege. No UPDATE policy exists
-- for users/schools/memberships, so these grants do not permit their mutation.
GRANT UPDATE(status) ON identity.users, tenancy.schools, tenancy.memberships TO schoolos_runtime;
GRANT UPDATE(revoked_at) ON identity.sessions TO schoolos_runtime;
GRANT INSERT ON audit.events TO schoolos_runtime;

-- +goose Down
-- Remove policy dependencies before dropping the referenced tables. This Down
-- correction was made during initial disposable-database verification, pre-release.
DROP POLICY school_read ON tenancy.schools;
DROP POLICY user_read ON identity.users;
DROP TABLE audit.events;
DROP TABLE tenancy.memberships;
DROP TABLE tenancy.schools;
DROP TABLE identity.sessions;
DROP TABLE identity.users;
DROP TABLE platform.schema_version;
DROP SCHEMA audit;
DROP SCHEMA tenancy;
DROP SCHEMA identity;
DROP SCHEMA platform;
