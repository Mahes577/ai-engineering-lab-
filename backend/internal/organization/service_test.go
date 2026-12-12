package organization
import "testing"
func TestPermissionCatalog(t *testing.T){for _,p:=range []string{PermissionOrganizationView,PermissionOrganizationManage,PermissionMembersView,PermissionMembersInvite,PermissionMembersManage,PermissionProjectsManage,PermissionAssessmentsManage,PermissionReportsView}{if !AllowedPermissions[p]{t.Fatalf("missing permission %s",p)}};if AllowedPermissions["student"]||AllowedPermissions["recruiter"]{t.Fatal("user category must not be a permission")}}
