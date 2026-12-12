package organization

import (
 "context"
 "crypto/sha256"
 "errors"
 "time"

 "github.com/google/uuid"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/jackc/pgx/v5/pgconn"
)

var ErrNotFound = errors.New("record not found")
var ErrConflict = errors.New("organization already exists")
var ErrLastManager = errors.New("organization must retain at least one manager")
var ErrInvalidInvitation = errors.New("invitation is invalid or expired")
var ErrForbidden = errors.New("insufficient organization permission")
var ErrInvitationFinalized = errors.New("invitation has already been accepted")
var ErrAlreadyMember = errors.New("user is already an active organization member")

type Repository struct { db *pgxpool.Pool }
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db:db} }

func (r *Repository) Create(ctx context.Context,creator uuid.UUID,name,slug string)(Organization,error) {
 tx,e:=r.db.Begin(ctx); if e!=nil{return Organization{},e}; defer tx.Rollback(ctx)
 var o Organization
 e=tx.QueryRow(ctx,`INSERT INTO organizations(id,name,slug,created_by) VALUES($1,$2,$3,$4) RETURNING id,name,slug,created_by,created_at,updated_at`,uuid.New(),name,slug,creator).Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt)
 if e!=nil{var pe *pgconn.PgError;if errors.As(e,&pe)&&pe.Code=="23505"{return Organization{},ErrConflict};return Organization{},e}
 mid:=uuid.New()
 if _,e=tx.Exec(ctx,`INSERT INTO organization_memberships(id,organization_id,user_id) VALUES($1,$2,$3)`,mid,o.ID,creator);e!=nil{return Organization{},e}
 ps:=[]string{PermissionOrganizationView,PermissionOrganizationManage,PermissionMembersView,PermissionMembersInvite,PermissionMembersManage,PermissionProjectsManage,PermissionAssessmentsManage,PermissionReportsView}
 for _,p:=range ps { if _,e=tx.Exec(ctx,`INSERT INTO organization_membership_permissions(membership_id,permission) VALUES($1,$2)`,mid,p);e!=nil{return Organization{},e} }
 if e=tx.Commit(ctx);e!=nil{return Organization{},e}; return o,nil
}
func (r *Repository) List(ctx context.Context,user uuid.UUID)([]Organization,error) {
 rows,e:=r.db.Query(ctx,`SELECT o.id,o.name,o.slug,o.created_by,o.created_at,o.updated_at FROM organizations o JOIN organization_memberships m ON m.organization_id=o.id WHERE m.user_id=$1 AND m.status='active' ORDER BY o.name`,user)
 if e!=nil{return nil,e}; defer rows.Close(); out:=[]Organization{}
 for rows.Next(){var o Organization;if e=rows.Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt);e!=nil{return nil,e};out=append(out,o)}
 return out,rows.Err()
}
func (r *Repository) Get(ctx context.Context,id uuid.UUID)(Organization,error) {
 var o Organization;e:=r.db.QueryRow(ctx,`SELECT id,name,slug,created_by,created_at,updated_at FROM organizations WHERE id=$1`,id).Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt)
 if errors.Is(e,pgx.ErrNoRows){return Organization{},ErrNotFound};return o,e
}
func (r *Repository) Update(ctx context.Context,id uuid.UUID,name string)(Organization,error) {
 var o Organization;e:=r.db.QueryRow(ctx,`UPDATE organizations SET name=$2,updated_at=NOW() WHERE id=$1 RETURNING id,name,slug,created_by,created_at,updated_at`,id,name).Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt)
 if errors.Is(e,pgx.ErrNoRows){return Organization{},ErrNotFound};return o,e
}

// UpdateAuthorized checks the actor's authority under the same organization row
// lock as the mutation, preventing permission-revocation TOCTOU races.
func (r *Repository) UpdateAuthorized(ctx context.Context,actor,org uuid.UUID,name string)(Organization,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return Organization{},e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return Organization{},e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionOrganizationManage)
 if e!=nil{return Organization{},e};if !allowed{return Organization{},ErrForbidden}
 var o Organization
 e=tx.QueryRow(ctx,`UPDATE organizations SET name=$2,updated_at=NOW() WHERE id=$1 RETURNING id,name,slug,created_by,created_at,updated_at`,org,name).Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt)
 if errors.Is(e,pgx.ErrNoRows){return Organization{},ErrNotFound};if e!=nil{return Organization{},e}
 if e=tx.Commit(ctx);e!=nil{return Organization{},e};return o,nil
}
func (r *Repository) HasPermission(ctx context.Context,user,org uuid.UUID,p string)(bool,error) {
 var ok bool;e:=r.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM organization_memberships m JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.user_id=$1 AND m.organization_id=$2 AND m.status='active' AND p.permission=$3)`,user,org,p).Scan(&ok);return ok,e
}

func (r *Repository) GetAuthorized(ctx context.Context,actor,org uuid.UUID)(Organization,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return Organization{},e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return Organization{},e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionOrganizationView);if e!=nil{return Organization{},e};if !allowed{return Organization{},ErrForbidden}
 var o Organization
 e=tx.QueryRow(ctx,"SELECT id,name,slug,created_by,created_at,updated_at FROM organizations WHERE id=$1",org).Scan(&o.ID,&o.Name,&o.Slug,&o.CreatedBy,&o.CreatedAt,&o.UpdatedAt)
 if errors.Is(e,pgx.ErrNoRows){return Organization{},ErrNotFound};if e!=nil{return Organization{},e}
 if e=tx.Commit(ctx);e!=nil{return Organization{},e};return o,nil
}
func (r *Repository) MembersAuthorized(ctx context.Context,actor,org uuid.UUID)([]Member,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return nil,e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionMembersView);if e!=nil{return nil,e};if !allowed{return nil,ErrForbidden}
 rows,e:=tx.Query(ctx,"SELECT u.id,u.email,u.display_name,m.status,COALESCE(array_agg(p.permission) FILTER(WHERE p.permission IS NOT NULL),'{}'),m.created_at FROM organization_memberships m JOIN users u ON u.id=m.user_id LEFT JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.organization_id=$1 GROUP BY u.id,m.id ORDER BY u.email",org)
 if e!=nil{return nil,e}
 out:=[]Member{}
 for rows.Next(){var m Member;if e=rows.Scan(&m.UserID,&m.Email,&m.DisplayName,&m.Status,&m.Permissions,&m.JoinedAt);e!=nil{rows.Close();return nil,e};out=append(out,m)}
 if e=rows.Err();e!=nil{rows.Close();return nil,e};rows.Close()
 if e=tx.Commit(ctx);e!=nil{return nil,e};return out,nil
}

func (r *Repository) Members(ctx context.Context,org uuid.UUID)([]Member,error) {
 rows,e:=r.db.Query(ctx,`SELECT u.id,u.email,u.display_name,m.status,COALESCE(array_agg(p.permission) FILTER(WHERE p.permission IS NOT NULL),'{}'),m.created_at FROM organization_memberships m JOIN users u ON u.id=m.user_id LEFT JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.organization_id=$1 GROUP BY u.id,m.id ORDER BY u.email`,org)
 if e!=nil{return nil,e};defer rows.Close();out:=[]Member{}
 for rows.Next(){var m Member;if e=rows.Scan(&m.UserID,&m.Email,&m.DisplayName,&m.Status,&m.Permissions,&m.JoinedAt);e!=nil{return nil,e};out=append(out,m)}
 return out,rows.Err()
}

// lockOrganization serializes role changes and member removals for one organization.
// This makes the last-manager invariant safe under concurrent transactions.
func lockOrganization(ctx context.Context,tx pgx.Tx,org uuid.UUID) error {
 var id uuid.UUID
 e:=tx.QueryRow(ctx,`SELECT id FROM organizations WHERE id=$1 FOR UPDATE`,org).Scan(&id)
 if errors.Is(e,pgx.ErrNoRows){return ErrNotFound};return e
}
func actorHasPermission(ctx context.Context,tx pgx.Tx,actor,org uuid.UUID,p string)(bool,error) {
 var ok bool;e:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM organization_memberships m JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active' AND p.permission=$3)`,org,actor,p).Scan(&ok);return ok,e
}
func isManager(ctx context.Context,tx pgx.Tx,user,org uuid.UUID)(bool,error) {
 return actorHasPermission(ctx,tx,user,org,PermissionOrganizationManage)
}
func actorHasPermissions(ctx context.Context,tx pgx.Tx,actor,org uuid.UUID,permissions []string)(bool,error) {
 for _,permission:=range permissions {
  allowed,err:=actorHasPermission(ctx,tx,actor,org,permission)
  if err!=nil{return false,err}
  if !allowed{return false,nil}
 }
 return true,nil
}

func (r *Repository) SetPermissions(ctx context.Context,actor,org,user uuid.UUID,ps []string)error {
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionMembersManage);if e!=nil{return e};if !allowed{return ErrForbidden}
 manager,e:=isManager(ctx,tx,actor,org);if e!=nil{return e}
 if !manager {
  canDelegate,err:=actorHasPermissions(ctx,tx,actor,org,ps);if err!=nil{return err}
  if !canDelegate{return ErrForbidden}
 }
 var mid uuid.UUID;var targetIsManager bool
 e=tx.QueryRow(ctx,`SELECT m.id,EXISTS(SELECT 1 FROM organization_membership_permissions p WHERE p.membership_id=m.id AND p.permission=$3) FROM organization_memberships m WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active' FOR UPDATE`,org,user,PermissionOrganizationManage).Scan(&mid,&targetIsManager)
 if errors.Is(e,pgx.ErrNoRows){return ErrNotFound};if e!=nil{return e}
 if targetIsManager && actor!=user && !manager { return ErrForbidden }
 willBeManager:=false;for _,p:=range ps{if p==PermissionOrganizationManage{willBeManager=true}}
 if targetIsManager&&!willBeManager {
  var n int;e=tx.QueryRow(ctx,`SELECT COUNT(*) FROM organization_memberships m JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.organization_id=$1 AND m.user_id<>$2 AND m.status='active' AND p.permission=$3`,org,user,PermissionOrganizationManage).Scan(&n)
  if e!=nil{return e};if n==0{return ErrLastManager}
 }
 if _,e=tx.Exec(ctx,`DELETE FROM organization_membership_permissions WHERE membership_id=$1`,mid);e!=nil{return e}
 for _,p:=range ps{if _,e=tx.Exec(ctx,`INSERT INTO organization_membership_permissions(membership_id,permission) VALUES($1,$2)`,mid,p);e!=nil{return e}}
 return tx.Commit(ctx)
}
func (r *Repository) RemoveMember(ctx context.Context,actor,org,user uuid.UUID)error {
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionMembersManage);if e!=nil{return e};if !allowed{return ErrForbidden}
 var mid uuid.UUID;var manager bool
 e=tx.QueryRow(ctx,`SELECT m.id,EXISTS(SELECT 1 FROM organization_membership_permissions p WHERE p.membership_id=m.id AND p.permission=$3) FROM organization_memberships m WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active' FOR UPDATE`,org,user,PermissionOrganizationManage).Scan(&mid,&manager)
 if errors.Is(e,pgx.ErrNoRows){return ErrNotFound};if e!=nil{return e}
 actorManager,e:=isManager(ctx,tx,actor,org);if e!=nil{return e};if manager && actor!=user && !actorManager{return ErrForbidden}
 if manager{var n int;e=tx.QueryRow(ctx,`SELECT COUNT(*) FROM organization_memberships m JOIN organization_membership_permissions p ON p.membership_id=m.id WHERE m.organization_id=$1 AND m.user_id<>$2 AND m.status='active' AND p.permission=$3`,org,user,PermissionOrganizationManage).Scan(&n);if e!=nil{return e};if n==0{return ErrLastManager}}
 if _,e=tx.Exec(ctx,`DELETE FROM organization_memberships WHERE id=$1`,mid);e!=nil{return e};return tx.Commit(ctx)
}
func (r *Repository) CreateInvitation(ctx context.Context,org,inviter uuid.UUID,email string,hash []byte,expiry time.Time,ps []string)(Invitation,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return Invitation{},e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return Invitation{},e}
 allowed,e:=actorHasPermission(ctx,tx,inviter,org,PermissionMembersInvite);if e!=nil{return Invitation{},e};if !allowed{return Invitation{},ErrForbidden}
 manager,e:=isManager(ctx,tx,inviter,org);if e!=nil{return Invitation{},e}
 if !manager {
  canDelegate,err:=actorHasPermissions(ctx,tx,inviter,org,ps);if err!=nil{return Invitation{},err}
  if !canDelegate{return Invitation{},ErrForbidden}
 }
 var i Invitation
 e=tx.QueryRow(ctx,`INSERT INTO organization_invitations(id,organization_id,email,token_hash,invited_by,expires_at) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,organization_id,email,expires_at`,uuid.New(),org,email,hash,inviter,expiry).Scan(&i.ID,&i.OrganizationID,&i.Email,&i.ExpiresAt)
 if e!=nil{return Invitation{},e}
 for _,p:=range ps{if _,e=tx.Exec(ctx,`INSERT INTO organization_invitation_permissions(invitation_id,permission) VALUES($1,$2)`,i.ID,p);e!=nil{return Invitation{},e}}
 return i,tx.Commit(ctx)
}
func (r *Repository) AcceptInvitation(ctx context.Context,user uuid.UUID,email string,hash []byte)error {
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 // Lock order is organization then invitation for both acceptance and revocation.
 var org uuid.UUID
 e=tx.QueryRow(ctx,`SELECT organization_id FROM organization_invitations WHERE token_hash=$1`,hash).Scan(&org)
 if errors.Is(e,pgx.ErrNoRows){return ErrInvalidInvitation};if e!=nil{return e}
 if e=lockOrganization(ctx,tx,org);e!=nil{return e}
 var iid uuid.UUID;var invited string
 e=tx.QueryRow(ctx,`SELECT id,email FROM organization_invitations WHERE token_hash=$1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>NOW() FOR UPDATE`,hash).Scan(&iid,&invited)
 if errors.Is(e,pgx.ErrNoRows){return ErrInvalidInvitation};if e!=nil{return e};if invited!=email{return ErrInvalidInvitation}
 var alreadyMember bool
 e=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND user_id=$2 AND status='active')`,org,user).Scan(&alreadyMember)
 if e!=nil{return e};if alreadyMember{return ErrAlreadyMember}
 mid:=uuid.New()
 e=tx.QueryRow(ctx,`INSERT INTO organization_memberships(id,organization_id,user_id,status) VALUES($1,$2,$3,'active') RETURNING id`,mid,org,user).Scan(&mid)
 if e!=nil{return e}
 rows,e:=tx.Query(ctx,`SELECT permission FROM organization_invitation_permissions WHERE invitation_id=$1`,iid);if e!=nil{return e}
 var ps []string
 for rows.Next(){var p string;if e=rows.Scan(&p);e!=nil{rows.Close();return e};ps=append(ps,p)}
 if e=rows.Err();e!=nil{rows.Close();return e};rows.Close()
 for _,p:=range ps{if _,e=tx.Exec(ctx,`INSERT INTO organization_membership_permissions(membership_id,permission) VALUES($1,$2) ON CONFLICT DO NOTHING`,mid,p);e!=nil{return e}}
 if _,e=tx.Exec(ctx,`UPDATE organization_invitations SET accepted_at=NOW() WHERE id=$1`,iid);e!=nil{return e}
 return tx.Commit(ctx)
}

func (r *Repository) RevokeInvitation(ctx context.Context,actor,org,invitation uuid.UUID)error {
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionMembersManage);if e!=nil{return e};if !allowed{return ErrForbidden}
 var accepted,revoked *time.Time
 e=tx.QueryRow(ctx,`SELECT accepted_at,revoked_at FROM organization_invitations WHERE id=$1 AND organization_id=$2 FOR UPDATE`,invitation,org).Scan(&accepted,&revoked)
 if errors.Is(e,pgx.ErrNoRows){return ErrNotFound};if e!=nil{return e}
 if accepted!=nil{return ErrInvitationFinalized}
 if revoked!=nil{return tx.Commit(ctx)}
 if _,e=tx.Exec(ctx,`UPDATE organization_invitations SET revoked_at=NOW() WHERE id=$1 AND organization_id=$2 AND revoked_at IS NULL AND accepted_at IS NULL`,invitation,org);e!=nil{return e}
 return tx.Commit(ctx)
}

func TokenHash(t string)[]byte{s:=sha256.Sum256([]byte(t));return s[:]}


func (r *Repository) InvitationsAuthorized(ctx context.Context,actor,org uuid.UUID)([]Invitation,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return nil,e}
 allowed,e:=actorHasPermission(ctx,tx,actor,org,PermissionMembersManage);if e!=nil{return nil,e}
 if !allowed{return nil,ErrForbidden}
 rows,e:=tx.Query(ctx,`
SELECT i.id,i.organization_id,i.email,i.expires_at,i.created_at,
 CASE WHEN i.accepted_at IS NOT NULL THEN 'accepted'
      WHEN i.revoked_at IS NOT NULL THEN 'revoked'
      WHEN i.expires_at<=NOW() THEN 'expired'
      ELSE 'pending' END,
 COALESCE(array_agg(p.permission) FILTER (WHERE p.permission IS NOT NULL),'{}')
FROM organization_invitations i
LEFT JOIN organization_invitation_permissions p ON p.invitation_id=i.id
WHERE i.organization_id=$1
GROUP BY i.id
ORDER BY i.created_at DESC`,org)
 if e!=nil{return nil,e}
 out:=[]Invitation{}
 for rows.Next(){var i Invitation;if e=rows.Scan(&i.ID,&i.OrganizationID,&i.Email,&i.ExpiresAt,&i.CreatedAt,&i.Status,&i.Permissions);e!=nil{rows.Close();return nil,e};out=append(out,i)}
 if e=rows.Err();e!=nil{rows.Close();return nil,e};rows.Close()
 if e=tx.Commit(ctx);e!=nil{return nil,e}
 return out,nil
}


func (r *Repository) CurrentMemberAuthorized(ctx context.Context,actor,org uuid.UUID)(Member,error) {
 tx,e:=r.db.Begin(ctx);if e!=nil{return Member{},e};defer tx.Rollback(ctx)
 if e=lockOrganization(ctx,tx,org);e!=nil{return Member{},e}
 var member Member
 e=tx.QueryRow(ctx,`
SELECT u.id,u.email,u.display_name,m.status,
 COALESCE(array_agg(p.permission) FILTER (WHERE p.permission IS NOT NULL),'{}'),
 m.created_at
FROM organization_memberships m
JOIN users u ON u.id=m.user_id
LEFT JOIN organization_membership_permissions p ON p.membership_id=m.id
WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active'
GROUP BY u.id,m.id`,org,actor).Scan(&member.UserID,&member.Email,&member.DisplayName,&member.Status,&member.Permissions,&member.JoinedAt)
 if errors.Is(e,pgx.ErrNoRows){return Member{},ErrNotFound};if e!=nil{return Member{},e}
 if e=tx.Commit(ctx);e!=nil{return Member{},e}
 return member,nil
}
