package organization
import("time";"github.com/google/uuid")
type Organization struct{ID uuid.UUID `json:"id"`;Name string `json:"name"`;Slug string `json:"slug"`;CreatedBy uuid.UUID `json:"created_by"`;CreatedAt time.Time `json:"created_at"`;UpdatedAt time.Time `json:"updated_at"`}
type Member struct{UserID uuid.UUID `json:"user_id"`;Email string `json:"email"`;DisplayName string `json:"display_name"`;Status string `json:"status"`;Permissions []string `json:"permissions"`;JoinedAt time.Time `json:"joined_at"`}
type Invitation struct{ID uuid.UUID `json:"id"`;OrganizationID uuid.UUID `json:"organization_id"`;Email string `json:"email"`;ExpiresAt time.Time `json:"expires_at"`}
const(PermissionOrganizationView="organization.view";PermissionOrganizationManage="organization.manage";PermissionMembersView="members.view";PermissionMembersInvite="members.invite";PermissionMembersManage="members.manage";PermissionProjectsManage="projects.manage";PermissionAssessmentsManage="assessments.manage";PermissionReportsView="reports.view")
var AllowedPermissions=map[string]bool{PermissionOrganizationView:true,PermissionOrganizationManage:true,PermissionMembersView:true,PermissionMembersInvite:true,PermissionMembersManage:true,PermissionProjectsManage:true,PermissionAssessmentsManage:true,PermissionReportsView:true}
