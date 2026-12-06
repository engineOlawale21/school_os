export interface paths {
    "/api/v1/auth/signup": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["signup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/verify-email": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["verifyEmail"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/invitations/accept": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged invitation acceptance
         * @description Accepts a single-use school invitation. The invitation token determines the school, email, and role. New users set a password; existing users must provide their current password. The response never contains a session token. This route remains unavailable; the login test mode does not enable invitation acceptance.
         */
        post: operations["acceptInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/login/challenge": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create a login challenge (shared-development test only)
         * @description Enabled only when APP_ENV is shared-development and SCHOOL_OS_ENABLE_AUTH_TESTING=true. Otherwise returns 503. Uses test accounts in an isolated database; this mode does not enable public signup, invitation acceptance, recovery, or operator bootstrap.
         */
        post: operations["loginChallenge"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/login/verify": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Verify password (shared-development test only)
         * @description Enabled only when APP_ENV is shared-development and SCHOOL_OS_ENABLE_AUTH_TESTING=true. Otherwise returns 503. An account requiring MFA receives a restricted challenge and no session cookie.
         */
        post: operations["verifyPassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa/verify": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Verify MFA and issue a session (shared-development test only)
         * @description Enabled only when APP_ENV is shared-development and SCHOOL_OS_ENABLE_AUTH_TESTING=true. Otherwise returns 503. A session is issued only after successful MFA verification.
         */
        post: operations["verifyTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa/enroll": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["enrollMFA"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["confirmMFA"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa/enrollment": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Begin restricted first-factor MFA enrollment (shared-development test only)
         * @description Accepts only a password-verified challenge whose role snapshot requires MFA. Returns the secret for one-time display and never creates a session. Enabled only when APP_ENV is shared-development and SCHOOL_OS_ENABLE_AUTH_TESTING=true. Otherwise returns 503.
         */
        post: operations["beginRequiredMFAEnrollment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa/enrollment/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Complete restricted first-factor MFA enrollment (shared-development test only)
         * @description Confirms the first factor against a restricted challenge, consumes that challenge, and only then issues a full HttpOnly session cookie. The handler issues a full HttpOnly session only after successful factor confirmation. Enabled only when APP_ENV is shared-development and SCHOOL_OS_ENABLE_AUTH_TESTING=true. Otherwise returns 503.
         */
        post: operations["completeRequiredMFAEnrollment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/mfa": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        delete: operations["disableMFA"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/recovery-codes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["generateRecoveryCodes"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/recover": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["recoverAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/bootstrap/operator": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unavailable: staged identity workflow
         * @description Always returns 503 before executing application logic. Pending authentication, security and privacy acceptance; no session is issued or data mutated.
         */
        post: operations["bootstrapOperator"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get the authenticated user and session-bound logout CSRF token */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me/schools": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List only active schools with an active membership for this user
         * @description UUID-ordered keyset pagination. Membership changes may shorten a page. Cursors never grant access.
         */
        get: operations["listMySchools"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read an active school's basic profile
         * @description Authentication precedes validation. Missing, suspended and unauthorized schools all return 404.
         */
        get: operations["getSchool"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}/role-permissions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List centrally catalogued permissions that may be granted to a custom role
         * @description Requires school.roles.read. Inactive and nondelegable permissions are never returned.
         */
        get: operations["listDelegableRolePermissions"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}/roles": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** List active built-in and custom roles for an authorized school */
        get: operations["listSchoolRoles"];
        put?: never;
        /**
         * Create a custom school role using only delegable catalog permissions
         * @description Requires school.roles.manage. Creation and audit commit atomically.
         */
        post: operations["createSchoolRole"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}/roles/{roleId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Replace a custom role's display name and delegable permissions
         * @description Requires school.roles.manage. Built-in roles cannot be changed.
         */
        put: operations["updateSchoolRole"];
        post?: never;
        /**
         * Revoke a custom school role without deleting history
         * @description Requires school.roles.manage. Built-in roles cannot be revoked.
         */
        delete: operations["revokeSchoolRole"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}/invitations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List invitations for a school administrator
         * @description Requires school.membership.invite. Tokens and token digests are never returned.
         */
        get: operations["listSchoolInvitations"];
        put?: never;
        /**
         * Invite a verified email to a school-scoped role
         * @description Requires school.membership.invite and a valid session CSRF token. Invitation creation, audit and encrypted email outbox enqueue commit atomically. Tokens are random, stored only as digests, bound to this school, email and role, and expire after 72 hours. Invitation acceptance and authentication remain staged and unavailable.
         */
        post: operations["createSchoolInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/schools/{schoolId}/invitations/{invitationId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke a pending school invitation
         * @description Requires school.membership.invite. Revocation and audit commit atomically.
         */
        delete: operations["revokeSchoolInvitation"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/session": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke the current session and expire its cookie
         * @description Idempotent. Exact configured HTTPS Origin required. A cookie-bearing request also requires X-CSRF-Token from GET /me. Revocation and audit commit atomically. Absent/expired/revoked sessions return 204 after origin/CSRF checks.
         */
        delete: operations["logout"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/health/live": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Process liveness without a database dependency */
        get: operations["liveness"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/health/ready": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Check database access, safe runtime role and compatible schema */
        get: operations["readiness"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        Me: {
            /** Format: uuid */
            id: string;
            csrfToken: string;
        };
        School: {
            /** Format: uuid */
            id: string;
            displayName: string;
            timezone: string;
        };
        SchoolPage: {
            items: components["schemas"]["School"][];
            nextCursor: string | null;
        };
        RolePermission: {
            key: string;
            description: string;
        };
        SchoolRole: {
            /** Format: uuid */
            id: string;
            key: string;
            displayName: string;
            system: boolean;
            mfaRequired: boolean;
            permissions: string[];
        };
        SchoolRoleInput: {
            displayName: string;
            permissions: string[];
        };
        InvitationInput: {
            /** Format: email */
            email: string;
            /** Format: uuid */
            roleId: string;
        };
        Invitation: {
            /** Format: uuid */
            id: string;
            /** Format: email */
            email: string;
            /** Format: uuid */
            roleId: string;
            roleKey: string;
            roleName: string;
            /** @enum {string} */
            status: "pending" | "accepted" | "revoked" | "expired";
            /** Format: date-time */
            createdAt: string;
            /** Format: date-time */
            expiresAt: string;
        };
        InvitationPage: {
            items: components["schemas"]["Invitation"][];
            nextCursor: string | null;
        };
        Problem: {
            /** @constant */
            type: "about:blank";
            title: string;
            status: number;
            detail: string;
            /** Format: uri */
            instance: string;
            /** Format: uuid */
            requestId: string;
            errors?: {
                /** @enum {string} */
                field: "limit" | "cursor" | "schoolId" | "roleId" | "displayName" | "permissions" | "email" | "password" | "token" | "challengeToken" | "code" | "body";
                /** @enum {string} */
                code: "invalid_value" | "required" | "invalid_json";
            }[];
        };
        SignupRequest: {
            /** Format: email */
            email: string;
            password: string;
        };
        SignupResponse: {
            accepted: boolean;
        };
        VerifyEmailRequest: {
            token: string;
        };
        InvitationAcceptanceRequest: {
            token: string;
            password: string;
        };
        InvitationAcceptanceResponse: {
            accepted: boolean;
        };
        LoginRequest: {
            /** Format: email */
            email: string;
        };
        LoginChallengeResponse: {
            challengeToken: string;
        };
        LoginVerifyRequest: {
            challengeToken: string;
            password: string;
        };
        LoginVerifyResponse: {
            mfaChallengeToken?: string;
            mfaRequired: boolean;
            mfaEnrollmentRequired?: boolean;
        };
        TOTPVerifyRequest: {
            challengeToken: string;
            code: string;
        };
        TOTPConfirmRequest: {
            code: string;
        };
        MFAEnrollmentRequest: {
            challengeToken: string;
        };
        MFAEnrollmentConfirmRequest: {
            challengeToken: string;
            code: string;
        };
        EnrollMFAResponse: {
            secret: string;
            /** Format: uri */
            setupUri: string;
        };
        RecoveryCodesResponse: {
            codes: string[];
        };
        RecoverRequest: {
            /** Format: email */
            email: string;
            recoveryCode: string;
            newPassword: string;
        };
        BootstrapRequest: {
            /** Format: email */
            email: string;
            password: string;
        };
        BootstrapResponse: {
            /** Format: uuid */
            userId: string;
        };
    };
    responses: {
        /** @description Healthy */
        Healthy: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": {
                    /** @constant */
                    status: "ok";
                };
            };
        };
        /** @description RFC 9457 problem; status matches HTTP status. No internal error or resource existence is disclosed. Every response includes X-Request-ID and Cache-Control no-store. */
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        SchoolId: string;
        MutationOrigin: string;
        /** @description Session-bound token returned by GET /api/v1/me. */
        CSRFToken: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    signup: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SignupRequest"];
            };
        };
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    verifyEmail: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["VerifyEmailRequest"];
            };
        };
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    acceptInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationAcceptanceRequest"];
            };
        };
        responses: {
            /** @description Invitation accepted. Sign in separately to continue. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationAcceptanceResponse"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    loginChallenge: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LoginRequest"];
            };
        };
        responses: {
            /** @description A short-lived login challenge. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LoginChallengeResponse"];
                };
            };
            401: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    verifyPassword: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LoginVerifyRequest"];
            };
        };
        responses: {
            /** @description Password accepted; a session cookie is issued only when MFA is not required. */
            200: {
                headers: {
                    /** @description Secure, HttpOnly, SameSite=Lax __Host-schoolos_session cookie; maximum age eight hours; only when MFA is not required. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LoginVerifyResponse"];
                };
            };
            401: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    verifyTOTP: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TOTPVerifyRequest"];
            };
        };
        responses: {
            /** @description MFA verified and session issued as a secure HttpOnly cookie. */
            200: {
                headers: {
                    /** @description Secure, HttpOnly, SameSite=Lax __Host-schoolos_session cookie; maximum age eight hours. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LoginVerifyResponse"];
                };
            };
            401: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    enrollMFA: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    confirmMFA: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TOTPConfirmRequest"];
            };
        };
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    beginRequiredMFAEnrollment: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MFAEnrollmentRequest"];
            };
        };
        responses: {
            /** @description Secret and setup URI for one-time display. No session is issued. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EnrollMFAResponse"];
                };
            };
            401: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    completeRequiredMFAEnrollment: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MFAEnrollmentConfirmRequest"];
            };
        };
        responses: {
            /** @description MFA confirmed and full session issued as a secure HttpOnly cookie. */
            200: {
                headers: {
                    /** @description Secure, HttpOnly, SameSite=Lax __Host-schoolos_session cookie; maximum age eight hours. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LoginVerifyResponse"];
                };
            };
            401: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    disableMFA: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    generateRecoveryCodes: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    recoverAccount: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RecoverRequest"];
            };
        };
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    bootstrapOperator: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["BootstrapRequest"];
            };
        };
        responses: {
            503: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Active user and session. Cache-Control is no-store. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            401: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listMySchools: {
        parameters: {
            query?: {
                limit?: number;
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Authorized schools only; no-store. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SchoolPage"];
                };
            };
            401: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    getSchool: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                schoolId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Authorized school; no-store. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["School"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listDelegableRolePermissions: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                schoolId: components["parameters"]["SchoolId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Active delegable permissions. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RolePermission"][];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listSchoolRoles: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                schoolId: components["parameters"]["SchoolId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Active school roles and effective permission keys. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SchoolRole"][];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    createSchoolRole: {
        parameters: {
            query?: never;
            header: {
                Origin: components["parameters"]["MutationOrigin"];
                /** @description Session-bound token returned by GET /api/v1/me. */
                "X-CSRF-Token": components["parameters"]["CSRFToken"];
            };
            path: {
                schoolId: components["parameters"]["SchoolId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SchoolRoleInput"];
            };
        };
        responses: {
            /** @description Created role. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SchoolRole"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    updateSchoolRole: {
        parameters: {
            query?: never;
            header: {
                Origin: components["parameters"]["MutationOrigin"];
                /** @description Session-bound token returned by GET /api/v1/me. */
                "X-CSRF-Token": components["parameters"]["CSRFToken"];
            };
            path: {
                schoolId: components["parameters"]["SchoolId"];
                roleId: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SchoolRoleInput"];
            };
        };
        responses: {
            /** @description Updated role. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SchoolRole"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    revokeSchoolRole: {
        parameters: {
            query?: never;
            header: {
                Origin: components["parameters"]["MutationOrigin"];
                /** @description Session-bound token returned by GET /api/v1/me. */
                "X-CSRF-Token": components["parameters"]["CSRFToken"];
            };
            path: {
                schoolId: components["parameters"]["SchoolId"];
                roleId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Role revoked. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listSchoolInvitations: {
        parameters: {
            query?: {
                limit?: number;
                cursor?: string;
            };
            header?: never;
            path: {
                schoolId: components["parameters"]["SchoolId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description A page of school invitations. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationPage"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    createSchoolInvitation: {
        parameters: {
            query?: never;
            header: {
                Origin: components["parameters"]["MutationOrigin"];
                /** @description Session-bound token returned by GET /api/v1/me. */
                "X-CSRF-Token": components["parameters"]["CSRFToken"];
            };
            path: {
                schoolId: components["parameters"]["SchoolId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationInput"];
            };
        };
        responses: {
            /** @description Invitation created. The response never contains its token. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Invitation"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    revokeSchoolInvitation: {
        parameters: {
            query?: never;
            header: {
                Origin: components["parameters"]["MutationOrigin"];
                /** @description Session-bound token returned by GET /api/v1/me. */
                "X-CSRF-Token": components["parameters"]["CSRFToken"];
            };
            path: {
                schoolId: components["parameters"]["SchoolId"];
                invitationId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Invitation revoked. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header: {
                Origin: string;
                /** @description Required when a session cookie is present. */
                "X-CSRF-Token"?: string;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cookie expired; no response body. */
            204: {
                headers: {
                    /** @description Secure, HttpOnly, SameSite=Lax, Path=/; no Domain; Max-Age=0. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            403: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    liveness: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Healthy"];
        };
    };
    readiness: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Healthy"];
            503: components["responses"]["Problem"];
        };
    };
}
