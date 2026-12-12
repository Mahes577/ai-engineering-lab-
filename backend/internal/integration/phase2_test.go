package integration

import (
 "context"
 "os"
 "sync"
 "testing"
 "time"

 "github.com/Mahes577/ai-engineering-lab-/backend/internal/auth"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/database"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/organization"
 "github.com/google/uuid"
 "github.com/jackc/pgx/v5/pgxpool"
)

func testServices(t *testing.T)(*auth.Service,*organization.Service,*pgxpool.Pool,func()) {
 t.Helper()
 dsn:=os.Getenv("TEST_DATABASE_URL")
 if dsn=="" { t.Skip("TEST_DATABASE_URL is not set; PostgreSQL integration test skipped") }
 db,err:=database.NewPool(context.Background(),dsn); if err!=nil { t.Fatal(err) }
 a:=auth.NewService(auth.NewRepository(db),[]byte("integration-test-secret-32-bytes-long"),15*time.Minute,24*time.Hour)
 o:=organization.NewService(organization.NewRepository(db))
 return a,o,db,db.Close
}
func newIdentity(t *testing.T,a *auth.Service)(auth.User,auth.TokenPair) {
 t.Helper()
 u,verificationToken,err:=a.Register(context.Background(),uuid.NewString()+"@example.test","Integration User","correct-horse-battery-123")
 if err!=nil { t.Fatal(err) }
 if err=a.VerifyEmail(context.Background(),verificationToken);err!=nil { t.Fatal(err) }
 verifiedUser,pair,err:=a.Login(context.Background(),u.Email,"correct-horse-battery-123")
 if err!=nil { t.Fatal(err) }
 return verifiedUser,pair
}

func TestEmailVerificationRequiredAndSingleUse(t *testing.T) {
 a,_,db,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 email:=uuid.NewString()+"@example.test"
 user,token,err:=a.Register(ctx,email,"Pending User","correct-horse-battery-123")
 if err!=nil { t.Fatal(err) }
 if user.EmailVerifiedAt!=nil { t.Fatal("new account unexpectedly verified") }
 repo:=auth.NewRepository(db)
 oldJTI:=uuid.New()
 if err=repo.CreateRefreshSession(ctx,user.ID,oldJTI,time.Now().Add(time.Hour));err!=nil { t.Fatal(err) }
 if _,err=repo.RotateRefreshSession(ctx,oldJTI,uuid.New(),time.Now().Add(time.Hour));err!=auth.ErrNotFound { t.Fatalf("unverified account refresh session should be rejected, got %v",err) }
 if _,_,err=a.Login(ctx,email,"correct-horse-battery-123");err!=auth.ErrEmailNotVerified { t.Fatalf("unverified login should be rejected, got %v",err) }
 if err=a.VerifyEmail(ctx,token);err!=nil { t.Fatalf("verification failed: %v",err) }
 if err=a.VerifyEmail(ctx,token);err!=auth.ErrInvalidVerificationToken { t.Fatalf("verification token reuse should fail, got %v",err) }
 verified,_,err:=a.Login(ctx,email,"correct-horse-battery-123")
 if err!=nil { t.Fatalf("verified account login failed: %v",err) }
 if verified.EmailVerifiedAt==nil { t.Fatal("verified timestamp was not persisted") }
}


func TestEmailVerificationResendRevokesPreviousToken(t *testing.T) {
 a,_,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 email:=uuid.NewString()+"@example.test"
 _,firstToken,err:=a.Register(ctx,email,"Resend User","correct-horse-battery-123")
 if err!=nil { t.Fatal(err) }
 _,secondToken,found,err:=a.ResendVerification(ctx,email)
 if err!=nil||!found { t.Fatalf("expected pending account resend: found=%v err=%v",found,err) }
 if err=a.VerifyEmail(ctx,firstToken);err!=auth.ErrInvalidVerificationToken { t.Fatalf("old token should be revoked: %v",err) }
 if err=a.VerifyEmail(ctx,secondToken);err!=nil { t.Fatalf("new token should verify: %v",err) }
 if _,_,found,err=a.ResendVerification(ctx,email);err!=nil||found { t.Fatalf("verified account should not receive a new token: found=%v err=%v",found,err) }
 if _,_,found,err=a.ResendVerification(ctx,uuid.NewString()+"@example.test");err!=nil||found { t.Fatalf("unknown account should not be disclosed: found=%v err=%v",found,err) }
}

func TestIdentityRegistrationLoginJWTAndRefreshRotation(t *testing.T) {
 a,_,_,closeDB:=testServices(t); defer closeDB(); ctx:=context.Background()
 u,_:=newIdentity(t,a)
 if _,_,err:=a.Login(ctx,u.Email,"correct-horse-battery-123"); err!=nil { t.Fatalf("login failed: %v",err) }
 if _,_,err:=a.Login(ctx,u.Email,"wrong-password"); err==nil { t.Fatal("wrong password accepted") }
 _,pair,err:=a.Login(ctx,u.Email,"correct-horse-battery-123"); if err!=nil { t.Fatal(err) }
 if _,err=a.Authenticate(pair.AccessToken);err!=nil { t.Fatalf("access token invalid: %v",err) }

 // Create multiple generations so replay of an ancestor must invalidate descendants.
 next,err:=a.Refresh(ctx,pair.RefreshToken);if err!=nil { t.Fatal(err) }
 newest,err:=a.Refresh(ctx,next.RefreshToken);if err!=nil { t.Fatal(err) }
 if _,err=a.Refresh(ctx,pair.RefreshToken);err==nil { t.Fatal("rotated refresh token reuse was accepted") }
 if _,err=a.Refresh(ctx,next.RefreshToken);err==nil { t.Fatal("replay did not invalidate the immediate descendant") }
 if _,err=a.Refresh(ctx,newest.RefreshToken);err==nil { t.Fatal("replay did not invalidate the later descendant") }

 // Ordinary logout revokes only the presented active session.
 _,logoutPair,err:=a.Login(ctx,u.Email,"correct-horse-battery-123");if err!=nil { t.Fatal(err) }
 if err=a.Logout(ctx,logoutPair.RefreshToken);err!=nil { t.Fatal(err) }
 if _,err=a.Refresh(ctx,logoutPair.RefreshToken);err==nil { t.Fatal("logged-out refresh token reused") }

 // Logging out with a previously rotated token must revoke the active descendant.
 _,staleLogoutPair,err:=a.Login(ctx,u.Email,"correct-horse-battery-123");if err!=nil{t.Fatal(err)}
 child,err:=a.Refresh(ctx,staleLogoutPair.RefreshToken);if err!=nil{t.Fatal(err)}
 if err=a.Logout(ctx,staleLogoutPair.RefreshToken);err!=nil{t.Fatal(err)}
 if _,err=a.Refresh(ctx,child.RefreshToken);err==nil{t.Fatal("logout with a stale refresh token left its descendant active")}
}
func TestOrganizationPermissionBoundariesAndCrossOrganizationIsolation(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);member,_:=newIdentity(t,a)
 orgA,err:=o.Create(ctx,owner.ID,"Workspace A","workspace-a-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 otherOwner,_:=newIdentity(t,a);orgB,err:=o.Create(ctx,otherOwner.ID,"Workspace B","workspace-b-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,token,err:=o.Invite(ctx,orgA.ID,owner.ID,member.Email,[]string{organization.PermissionMembersManage,organization.PermissionMembersInvite});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,member.ID,member.Email,token);err!=nil{t.Fatal(err)}
 target,_:=newIdentity(t,a)
 _,targetToken,err:=o.Invite(ctx,orgA.ID,owner.ID,target.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,target.ID,target.Email,targetToken);err!=nil{t.Fatal(err)}
 if err=o.SetPermissions(ctx,member.ID,orgA.ID,member.ID,[]string{organization.PermissionOrganizationManage});err!=organization.ErrForbidden{t.Fatalf("self privilege escalation: %v",err)}
 if err=o.SetPermissions(ctx,member.ID,orgA.ID,target.ID,[]string{organization.PermissionAssessmentsManage});err!=organization.ErrForbidden{t.Fatalf("member manager granted permission it did not hold: %v",err)}
 if _,_,err=o.Invite(ctx,orgA.ID,member.ID,uuid.NewString()+"@example.test",[]string{organization.PermissionAssessmentsManage});err!=organization.ErrForbidden{t.Fatalf("member inviter granted permission it did not hold: %v",err)}
 _,tokenB,err:=o.Invite(ctx,orgB.ID,otherOwner.ID,member.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)};if err=o.AcceptInvitation(ctx,member.ID,member.Email,tokenB);err!=nil{t.Fatal(err)}
 if err=o.SetPermissions(ctx,owner.ID,orgB.ID,member.ID,[]string{organization.PermissionMembersView});err!=organization.ErrForbidden{t.Fatalf("cross-organization permission mutation: %v",err)}
 if err=o.RemoveMember(ctx,owner.ID,orgB.ID,member.ID);err!=organization.ErrForbidden{t.Fatalf("cross-organization removal: %v",err)}
 if _,_,err=o.Invite(ctx,orgA.ID,member.ID,uuid.NewString()+"@example.test",[]string{organization.PermissionOrganizationManage});err!=organization.ErrForbidden{t.Fatalf("non-manager privileged invitation: %v",err)}
 if err=o.RemoveMember(ctx,owner.ID,orgA.ID,owner.ID);err!=organization.ErrLastManager{t.Fatalf("last manager removal: %v",err)}
}
func TestConcurrentManagerDemotionRetainsManager(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);second,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Concurrent Workspace","concurrent-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,token,err:=o.Invite(ctx,org.ID,owner.ID,second.Email,[]string{organization.PermissionOrganizationManage,organization.PermissionMembersManage,organization.PermissionMembersInvite,organization.PermissionOrganizationView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,second.ID,second.Email,token);err!=nil{t.Fatal(err)}
 var wg sync.WaitGroup;results:=make(chan error,2)
 for _,id:=range []uuid.UUID{owner.ID,second.ID} { wg.Add(1);go func(target uuid.UUID){defer wg.Done();results<-o.SetPermissions(ctx,target,org.ID,target,[]string{organization.PermissionMembersManage,organization.PermissionMembersInvite})}(id) }
 wg.Wait();close(results);success,lastManager:=0,0
 for err:=range results { if err==nil {success++} else if err==organization.ErrLastManager {lastManager++} else {t.Fatalf("unexpected concurrent demotion result: %v",err)} }
 if success!=1||lastManager!=1 {t.Fatalf("expected one demotion and one rejection; success=%d lastManager=%d",success,lastManager)}
 firstIsManager,err:=o.HasPermission(ctx,owner.ID,org.ID,organization.PermissionOrganizationManage);if err!=nil{t.Fatal(err)}
 secondIsManager,err:=o.HasPermission(ctx,second.ID,org.ID,organization.PermissionOrganizationManage);if err!=nil{t.Fatal(err)}
 if firstIsManager==secondIsManager {t.Fatalf("exactly one manager must remain; owner=%v second=%v",firstIsManager,secondIsManager)}
}

func TestInvitationRevocationPermissionsAcceptanceAndExpiration(t *testing.T) {
 a,o,db,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);inviter,_:=newIdentity(t,a);invitee,_:=newIdentity(t,a);outsider,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Invitation Lifecycle","invitation-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,grant,err:=o.Invite(ctx,org.ID,owner.ID,inviter.Email,[]string{organization.PermissionMembersInvite});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,inviter.ID,inviter.Email,grant);err!=nil{t.Fatal(err)}
 if _,_,err=o.Invite(ctx,org.ID,inviter.ID,uuid.NewString()+"@example.test",[]string{organization.PermissionOrganizationManage});err!=organization.ErrForbidden{t.Fatalf("non-manager privileged invite: %v",err)}
 pending,token,err:=o.Invite(ctx,org.ID,owner.ID,invitee.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if err=o.RevokeInvitation(ctx,outsider.ID,org.ID,pending.ID);err!=organization.ErrForbidden{t.Fatalf("unauthorized revoke: %v",err)}
 if err=o.RevokeInvitation(ctx,owner.ID,org.ID,pending.ID);err!=nil{t.Fatal(err)}
 if err=o.RevokeInvitation(ctx,owner.ID,org.ID,pending.ID);err!=nil{t.Fatalf("idempotent revoke: %v",err)}
 if err=o.AcceptInvitation(ctx,invitee.ID,invitee.Email,token);err!=organization.ErrInvalidInvitation{t.Fatalf("revoked invitation accepted: %v",err)}
 expired,expiredToken,err:=o.Invite(ctx,org.ID,owner.ID,uuid.NewString()+"@example.test",[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if _,err=db.Exec(ctx,`UPDATE organization_invitations SET created_at=NOW()-INTERVAL '2 days', expires_at=NOW()-INTERVAL '1 day' WHERE id=$1`,expired.ID);err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,uuid.New(),expired.Email,expiredToken);err!=organization.ErrInvalidInvitation{t.Fatalf("expired invitation accepted: %v",err)}
 accepted,acceptedToken,err:=o.Invite(ctx,org.ID,owner.ID,outsider.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,outsider.ID,outsider.Email,acceptedToken);err!=nil{t.Fatal(err)}
 if err=o.RevokeInvitation(ctx,owner.ID,org.ID,accepted.ID);err!=organization.ErrInvitationFinalized{t.Fatalf("accepted invitation revocation: %v",err)}
}

func TestConcurrentManagerRemovalRetainsExactlyOneActiveManager(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 first,_:=newIdentity(t,a);second,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,first.ID,"Concurrent Removal","remove-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,token,err:=o.Invite(ctx,org.ID,first.ID,second.Email,[]string{organization.PermissionOrganizationManage,organization.PermissionMembersManage,organization.PermissionMembersInvite,organization.PermissionOrganizationView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,second.ID,second.Email,token);err!=nil{t.Fatal(err)}
 start:=make(chan struct{});results:=make(chan error,2);var wg sync.WaitGroup
 for _,pair:=range []struct{actor,target uuid.UUID}{{first.ID,second.ID},{second.ID,first.ID}} {
  wg.Add(1);go func(actor,target uuid.UUID){defer wg.Done();<-start;results<-o.RemoveMember(ctx,actor,org.ID,target)}(pair.actor,pair.target)
 }
 close(start);wg.Wait();close(results)
 removed,denied:=0,0
 for e:=range results {if e==nil{removed++}else if e==organization.ErrForbidden||e==organization.ErrNotFound{denied++}else{t.Fatalf("unexpected concurrent removal result: %v",e)}}
 if removed!=1||denied!=1{t.Fatalf("expected one successful removal and one rejected request; removed=%d denied=%d",removed,denied)}
 members,err:=o.Members(ctx,org.ID);if err!=nil{t.Fatal(err)}
 activeManagers,activeMemberships:=0,0
 for _,m:=range members {if m.Status!="active"{continue};activeMemberships++;for _,p:=range m.Permissions{if p==organization.PermissionOrganizationManage{activeManagers++;break}}}
 if activeManagers!=1{t.Fatalf("expected exactly one active manager after concurrent removals, got %d",activeManagers)}
 if activeMemberships!=1{t.Fatalf("expected exactly one active membership after one removal, got %d",activeMemberships)}
}


func TestOrganizationRenameRechecksManagerPermissionAtomically(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);member,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Before Rename","rename-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,token,err:=o.Invite(ctx,org.ID,owner.ID,member.Email,[]string{organization.PermissionOrganizationView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,member.ID,member.Email,token);err!=nil{t.Fatal(err)}
 if _,err=o.UpdateAuthorized(ctx,member.ID,org.ID,"Unauthorized Rename");err!=organization.ErrForbidden{t.Fatalf("non-manager rename should be forbidden, got %v",err)}
 updated,err:=o.UpdateAuthorized(ctx,owner.ID,org.ID,"Authorized Rename");if err!=nil{t.Fatal(err)}
 if updated.Name!="Authorized Rename"{t.Fatalf("organization name not updated: %q",updated.Name)}
 if _,err=o.UpdateAuthorized(ctx,owner.ID,uuid.New(),"Missing Organization");err!=organization.ErrNotFound{t.Fatalf("missing organization should return not found, got %v",err)}
}


func TestRegistrationRollsBackUserWhenRefreshSessionInsertFails(t *testing.T) {
 a,_,db,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 existing,_:=newIdentity(t,a)
 var existingJTI uuid.UUID
 if err:=db.QueryRow(ctx,`SELECT jti FROM refresh_sessions WHERE user_id=$1 ORDER BY created_at DESC LIMIT 1`,existing.ID).Scan(&existingJTI);err!=nil{t.Fatal(err)}
 newID:=uuid.New()
 _,err:=auth.NewRepository(db).CreateUserWithRefreshSession(ctx,newID,uuid.NewString()+"@example.test","Atomic User","test-hash",existingJTI,time.Now().Add(time.Hour))
 if err==nil{t.Fatal("expected duplicate refresh-session ID to fail")}
 if _,err=auth.NewRepository(db).GetUserByID(ctx,newID);err!=auth.ErrNotFound{t.Fatalf("user insert was not rolled back: %v",err)}
}

func TestLoginAndRefreshPreserveDatabaseErrors(t *testing.T) {
 a,_,db,closeDB:=testServices(t);defer closeDB()
 user,pair:=newIdentity(t,a)
 db.Close()
 if _,_,err:=a.Login(context.Background(),user.Email,"wrong-password");err==nil||err==auth.ErrInvalidCredentials{t.Fatalf("database failure must not be reported as invalid credentials: %v",err)}
 if _,err:=a.Refresh(context.Background(),pair.RefreshToken);err==nil||err==auth.ErrInvalidToken{t.Fatalf("database failure must not be reported as invalid refresh token: %v",err)}
}


func TestAuthorizedOrganizationReadsAndDuplicateMembershipInvitation(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);member,_:=newIdentity(t,a);outsider,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Read Access Workspace","read-access-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 if _,err=o.GetAuthorized(ctx,outsider.ID,org.ID);err!=organization.ErrForbidden{t.Fatalf("unauthorized organization read: %v",err)}
 if _,err=o.MembersAuthorized(ctx,outsider.ID,org.ID);err!=organization.ErrForbidden{t.Fatalf("unauthorized member-list read: %v",err)}
 if _,err=o.GetAuthorized(ctx,owner.ID,org.ID);err!=nil{t.Fatalf("owner organization read failed: %v",err)}
 if _,err=o.MembersAuthorized(ctx,owner.ID,org.ID);err!=nil{t.Fatalf("owner member-list read failed: %v",err)}
 _,firstToken,err:=o.Invite(ctx,org.ID,owner.ID,member.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,member.ID,member.Email,firstToken);err!=nil{t.Fatal(err)}
 _,secondToken,err:=o.Invite(ctx,org.ID,owner.ID,member.Email,[]string{organization.PermissionMembersView});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,member.ID,member.Email,secondToken);err!=organization.ErrAlreadyMember{t.Fatalf("duplicate active membership should be rejected cleanly: %v",err)}
}


func TestConcurrentVerificationAndResendDoNotDeadlock(t *testing.T) {
    a, _, _, closeDB := testServices(t)
    defer closeDB()
    ctx := context.Background()

    for i := 0; i < 8; i++ {
        email := uuid.NewString() + "@example.test"
        _, token, err := a.Register(ctx, email, "Concurrent Verify", "correct-horse-battery-123")
        if err != nil { t.Fatal(err) }

        start := make(chan struct{})
        verifyResult := make(chan error, 1)
        resendResult := make(chan error, 1)
        go func() {
            <-start
            verifyResult <- a.VerifyEmail(ctx, token)
        }()
        go func() {
            <-start
            _, _, _, resendErr := a.ResendVerification(ctx, email)
            resendResult <- resendErr
        }()
        close(start)

        verifyErr := <-verifyResult
        resendErr := <-resendResult
        if verifyErr != nil && verifyErr != auth.ErrInvalidVerificationToken {
            t.Fatalf("verification/resend race returned unexpected verification error: %v", verifyErr)
        }
        if resendErr != nil {
            t.Fatalf("verification/resend race returned resend error: %v", resendErr)
        }
    }
}


func TestAuthorizedInvitationListingShowsLifecycleAndPermissions(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);invitee,_:=newIdentity(t,a);outsider,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Invitation Listing","invite-list-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 pending,_,err:=o.Invite(ctx,org.ID,owner.ID,invitee.Email,[]string{organization.PermissionMembersView,organization.PermissionReportsView});if err!=nil{t.Fatal(err)}
 rows,err:=o.InvitationsAuthorized(ctx,owner.ID,org.ID);if err!=nil{t.Fatal(err)}
 if len(rows)!=1{t.Fatalf("expected one invitation, got %d",len(rows))}
 if rows[0].ID!=pending.ID||rows[0].Status!="pending"{t.Fatalf("unexpected pending invitation: %+v",rows[0])}
 if len(rows[0].Permissions)!=2{t.Fatalf("expected invitation permissions, got %+v",rows[0].Permissions)}
 if _,err=o.InvitationsAuthorized(ctx,outsider.ID,org.ID);err!=organization.ErrForbidden{t.Fatalf("outsider invitation listing should be forbidden, got %v",err)}
 if err=o.RevokeInvitation(ctx,owner.ID,org.ID,pending.ID);err!=nil{t.Fatal(err)}
 rows,err=o.InvitationsAuthorized(ctx,owner.ID,org.ID);if err!=nil{t.Fatal(err)}
 if len(rows)!=1||rows[0].Status!="revoked"{t.Fatalf("revoked invitation status missing: %+v",rows)}
}


func TestCurrentMemberPermissionsAreReadableWithoutMemberDirectoryPermission(t *testing.T) {
 a,o,_,closeDB:=testServices(t);defer closeDB();ctx:=context.Background()
 owner,_:=newIdentity(t,a);member,_:=newIdentity(t,a)
 org,err:=o.Create(ctx,owner.ID,"Own Permission Context","own-permissions-"+uuid.NewString());if err!=nil{t.Fatal(err)}
 _,token,err:=o.Invite(ctx,org.ID,owner.ID,member.Email,[]string{organization.PermissionOrganizationView,organization.PermissionMembersInvite});if err!=nil{t.Fatal(err)}
 if err=o.AcceptInvitation(ctx,member.ID,member.Email,token);err!=nil{t.Fatal(err)}
 own,err:=o.CurrentMemberAuthorized(ctx,member.ID,org.ID);if err!=nil{t.Fatal(err)}
 if own.UserID!=member.ID||!containsPermission(own.Permissions,organization.PermissionMembersInvite){t.Fatalf("current membership permissions missing: %+v",own)}
 if containsPermission(own.Permissions,organization.PermissionMembersView){t.Fatal("test member unexpectedly has member-directory permission")}
 if _,err=o.MembersAuthorized(ctx,member.ID,org.ID);err!=organization.ErrForbidden{t.Fatalf("member directory should remain restricted, got %v",err)}
 if _,err=o.CurrentMemberAuthorized(ctx,owner.ID,uuid.New());err!=organization.ErrNotFound{t.Fatalf("non-member current membership should be not found, got %v",err)}
}

func containsPermission(permissions []string,want string)bool{for _,permission:=range permissions{if permission==want{return true}};return false}
