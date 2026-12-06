-- +goose Up
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (11, 12));
UPDATE platform.schema_version SET version = 12;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 12);

ALTER TABLE identity.sessions
    ADD COLUMN password_authenticated_at timestamptz,
    ADD COLUMN mfa_authenticated_at timestamptz,
    ADD CONSTRAINT sessions_auth_assurance_consistent CHECK (
        mfa_authenticated_at IS NULL
        OR (
            password_authenticated_at IS NOT NULL
            AND mfa_authenticated_at >= password_authenticated_at
        )
    );

-- +goose Down
-- Assurance metadata is preserved in production through forward migrations.
-- +goose StatementBegin
DO $$
BEGIN
    IF current_database() !~ '_test$' THEN
        RAISE EXCEPTION 'session assurance Down migration requires a disposable _test database';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version IN (11, 12));
UPDATE platform.schema_version SET version = 11;
ALTER TABLE platform.schema_version
    DROP CONSTRAINT schema_version_version_check,
    ADD CONSTRAINT schema_version_version_check CHECK (version = 11);

ALTER TABLE identity.sessions
    DROP CONSTRAINT sessions_auth_assurance_consistent,
    DROP COLUMN password_authenticated_at,
    DROP COLUMN mfa_authenticated_at;
