package organization
import ("context";"testing";"github.com/google/uuid")
func TestPermissionCatalog(t *testing.T){for _,p:=range []string{PermissionOrganizationView,PermissionOrganizationManage,PermissionMembersView,PermissionMembersInvite,PermissionMembersManage,PermissionProjectsManage,PermissionAssessmentsManage,PermissionReportsView}{if !AllowedPermissions[p]{t.Fatalf("missing permission %s",p)}};if AllowedPermissions["student"]||AllowedPermissions["recruiter"]{t.Fatal("user category must not be a permission")}}

func TestInvitationRejectsDisplayNameEmailAddress(t *testing.T){s:=NewService(nil);if _,_,err:=s.Invite(context.Background(),uuid.New(),uuid.New(),"Person <person@example.test>",nil);err!=ErrValidation{t.Fatalf("display-name email must be rejected: %v",err)}}
