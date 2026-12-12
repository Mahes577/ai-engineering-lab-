-- +goose Up
CREATE TABLE users (
 id UUID PRIMARY KEY,
 email TEXT NOT NULL UNIQUE,
 display_name TEXT NOT NULL,
 password_hash TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CONSTRAINT users_email_normalized CHECK (email=lower(email)),
 CONSTRAINT users_email_length CHECK (char_length(email) BETWEEN 3 AND 254),
 CONSTRAINT users_display_name_length CHECK (char_length(display_name) BETWEEN 2 AND 100)
);
CREATE TABLE refresh_sessions (
 jti UUID PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at TIMESTAMPTZ NOT NULL,
 revoked_at TIMESTAMPTZ,
 replaced_by UUID REFERENCES refresh_sessions(jti),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX refresh_sessions_user_idx ON refresh_sessions(user_id);
CREATE INDEX refresh_sessions_expiry_idx ON refresh_sessions(expires_at) WHERE revoked_at IS NULL;
CREATE TABLE organizations (
 id UUID PRIMARY KEY,
 name TEXT NOT NULL,
 slug TEXT NOT NULL UNIQUE,
 created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CONSTRAINT organizations_name_length CHECK (char_length(name) BETWEEN 2 AND 120),
 CONSTRAINT organizations_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
CREATE TABLE organization_memberships (
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','suspended')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 UNIQUE(organization_id,user_id)
);
CREATE INDEX organization_memberships_user_idx ON organization_memberships(user_id,status);
CREATE INDEX organization_memberships_org_idx ON organization_memberships(organization_id,status);
CREATE TABLE organization_membership_permissions (
 membership_id UUID NOT NULL REFERENCES organization_memberships(id) ON DELETE CASCADE,
 permission TEXT NOT NULL,
 granted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(membership_id,permission),
 CONSTRAINT membership_permission_format CHECK(permission ~ '^[a-z][a-z0-9_.:-]{1,79}$')
);
CREATE INDEX membership_permissions_permission_idx ON organization_membership_permissions(permission,membership_id);
CREATE TABLE organization_invitations (
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
 email TEXT NOT NULL,
 token_hash BYTEA NOT NULL UNIQUE,
 invited_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 expires_at TIMESTAMPTZ NOT NULL,
 accepted_at TIMESTAMPTZ,
 revoked_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CONSTRAINT invitation_email_normalized CHECK(email=lower(email)),
 CONSTRAINT invitation_expiry CHECK(expires_at>created_at)
);
CREATE INDEX organization_invitations_org_idx ON organization_invitations(organization_id,created_at DESC);
CREATE INDEX organization_invitations_email_idx ON organization_invitations(email) WHERE accepted_at IS NULL AND revoked_at IS NULL;
CREATE TABLE organization_invitation_permissions (
 invitation_id UUID NOT NULL REFERENCES organization_invitations(id) ON DELETE CASCADE,
 permission TEXT NOT NULL,
 PRIMARY KEY(invitation_id,permission)
);
-- +goose Down
DROP TABLE IF EXISTS organization_invitation_permissions;
DROP TABLE IF EXISTS organization_invitations;
DROP TABLE IF EXISTS organization_membership_permissions;
DROP TABLE IF EXISTS organization_memberships;
DROP TABLE IF EXISTS organizations;
DROP TABLE IF EXISTS refresh_sessions;
DROP TABLE IF EXISTS users;
