package httpapi
import("errors";"github.com/Mahes577/ai-engineering-lab-/backend/internal/auth";"github.com/Mahes577/ai-engineering-lab-/backend/internal/organization";"github.com/gin-gonic/gin";"github.com/google/uuid")
type createOrganizationRequest struct{Name string `json:"name" binding:"required,min=2,max=120"`;Slug string `json:"slug" binding:"required,min=2,max=80"`}
type updateOrganizationRequest struct{Name string `json:"name" binding:"required,min=2,max=120"`}
type permissionsRequest struct{Permissions []string `json:"permissions" binding:"required"`}
type invitationRequest struct{Email string `json:"email" binding:"required,email,max=254"`;Permissions []string `json:"permissions" binding:"required"`}
type acceptInvitationRequest struct{Token string `json:"token" binding:"required,min=32,max=128"`}
func createOrganizationHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){var q createOrganizationRequest;if c.ShouldBindJSON(&q)!=nil{badRequest(c);return};o,e:=s.Create(c.Request.Context(),currentUser(c),q.Name,q.Slug);if e!=nil{if errors.Is(e,organization.ErrValidation){badRequest(c);return};if errors.Is(e,organization.ErrConflict){fail(c,409,"organization_conflict","An organization with this slug already exists.");return};fail(c,500,"internal_error","Unable to create organization.");return};respond(c,201,o)}}
func listOrganizationsHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){v,e:=s.List(c.Request.Context(),currentUser(c));if e!=nil{fail(c,500,"internal_error","Unable to list organizations.");return};respond(c,200,v)}}
func getOrganizationHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){id,ok:=parseID(c,"orgID");if !ok{return};v,e:=s.GetAuthorized(c.Request.Context(),currentUser(c),id);if e!=nil{if errors.Is(e,organization.ErrForbidden)||errors.Is(e,organization.ErrNotFound){fail(c,404,"not_found","Organization was not found.");return};fail(c,500,"internal_error","Unable to load organization.");return};respond(c,200,v)}}
func updateOrganizationHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){id,ok:=parseID(c,"orgID");if !ok{return};var q updateOrganizationRequest;if c.ShouldBindJSON(&q)!=nil{badRequest(c);return};v,e:=s.UpdateAuthorized(c.Request.Context(),currentUser(c),id,q.Name);switch{case e==nil:respond(c,200,v);case errors.Is(e,organization.ErrValidation):badRequest(c);case errors.Is(e,organization.ErrForbidden):fail(c,403,"forbidden","You do not have permission to update this organization.");case errors.Is(e,organization.ErrNotFound):fail(c,404,"not_found","Organization was not found.");default:fail(c,500,"internal_error","Unable to update organization.")}}}
func listMembersHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){id,ok:=parseID(c,"orgID");if !ok{return};v,e:=s.MembersAuthorized(c.Request.Context(),currentUser(c),id);if e!=nil{if errors.Is(e,organization.ErrForbidden)||errors.Is(e,organization.ErrNotFound){fail(c,404,"not_found","Organization was not found.");return};fail(c,500,"internal_error","Unable to list members.");return};respond(c,200,v)}}
func setPermissionsHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){o,ok:=parseID(c,"orgID");if !ok{return};u,ok:=parsePathUUID(c,"userID");if !ok{return};var q permissionsRequest;if c.ShouldBindJSON(&q)!=nil{badRequest(c);return};e:=s.SetPermissions(c.Request.Context(),currentUser(c),o,u,q.Permissions);switch{case e==nil:respond(c,200,gin.H{"updated":true});case errors.Is(e,organization.ErrValidation):badRequest(c);case errors.Is(e,organization.ErrForbidden):fail(c,403,"forbidden","You cannot grant permissions beyond your organization authority.");case errors.Is(e,organization.ErrNotFound):fail(c,404,"not_found","Membership was not found.");case errors.Is(e,organization.ErrLastManager):fail(c,409,"last_manager","An organization must retain at least one manager.");default:fail(c,500,"internal_error","Unable to update permissions.")}}}
func removeMemberHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){o,ok:=parseID(c,"orgID");if !ok{return};u,ok:=parsePathUUID(c,"userID");if !ok{return};e:=s.RemoveMember(c.Request.Context(),currentUser(c),o,u);switch{case e==nil:respond(c,200,gin.H{"removed":true});case errors.Is(e,organization.ErrForbidden):fail(c,403,"forbidden","You cannot manage members in this organization.");case errors.Is(e,organization.ErrNotFound):fail(c,404,"not_found","Membership was not found.");case errors.Is(e,organization.ErrLastManager):fail(c,409,"last_manager","An organization must retain at least one manager.");default:fail(c,500,"internal_error","Unable to remove member.")}}}
func createInvitationHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){o,ok:=parseID(c,"orgID");if !ok{return};var q invitationRequest;if c.ShouldBindJSON(&q)!=nil{badRequest(c);return};i,token,e:=s.Invite(c.Request.Context(),o,currentUser(c),q.Email,q.Permissions);if e!=nil{if errors.Is(e,organization.ErrValidation){badRequest(c);return};if errors.Is(e,organization.ErrForbidden){fail(c,403,"forbidden","You cannot grant permissions beyond your organization authority.");return};fail(c,500,"internal_error","Unable to create invitation.");return};respond(c,201,gin.H{"invitation":i,"invitation_token":token,"delivery":"manual"})}}
func acceptInvitationHandler(s *organization.Service,a *auth.Service)gin.HandlerFunc{return func(c *gin.Context){var q acceptInvitationRequest;if c.ShouldBindJSON(&q)!=nil{badRequest(c);return};u,e:=a.Me(c.Request.Context(),currentUser(c));if e!=nil{fail(c,500,"internal_error","Unable to load current user.");return};if e=s.AcceptInvitation(c.Request.Context(),u.ID,u.Email,q.Token);e!=nil{if errors.Is(e,organization.ErrInvalidInvitation){fail(c,400,"invalid_invitation","Invitation is invalid, expired, revoked, or addressed to another account.");return};if errors.Is(e,organization.ErrAlreadyMember){fail(c,409,"already_member","This account is already an active member of the organization.");return};if errors.Is(e,organization.ErrNotFound){fail(c,404,"not_found","Invitation was not found.");return};if errors.Is(e,organization.ErrForbidden){fail(c,403,"forbidden","You cannot accept this invitation.");return};fail(c,500,"internal_error","Unable to accept invitation.");return};respond(c,200,gin.H{"accepted":true})}}
func parsePathUUID(c *gin.Context,key string)(uuid.UUID,bool){id,e:=uuid.Parse(c.Param(key));if e!=nil{fail(c,400,"invalid_id","The supplied identifier is invalid.");return uuid.Nil,false};return id,true}

func revokeInvitationHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){
 org,ok:=parseID(c,"orgID");if !ok{return};invitation,ok:=parsePathUUID(c,"invitationID");if !ok{return}
 err:=s.RevokeInvitation(c.Request.Context(),currentUser(c),org,invitation)
 switch {
 case err==nil:respond(c,200,gin.H{"revoked":true})
 case errors.Is(err,organization.ErrForbidden):fail(c,403,"forbidden","You cannot revoke invitations in this organization.")
 case errors.Is(err,organization.ErrNotFound):fail(c,404,"not_found","Invitation was not found.")
 case errors.Is(err,organization.ErrInvitationFinalized):fail(c,409,"invitation_finalized","An accepted invitation cannot be revoked.")
 default:fail(c,500,"internal_error","Unable to revoke invitation.")
 }
}}

func listInvitationsHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){
 org,ok:=parseID(c,"orgID");if !ok{return}
 items,err:=s.InvitationsAuthorized(c.Request.Context(),currentUser(c),org)
 switch {
 case err==nil:respond(c,200,items)
 case errors.Is(err,organization.ErrForbidden):fail(c,403,"forbidden","You cannot view invitations in this organization.")
 case errors.Is(err,organization.ErrNotFound):fail(c,404,"not_found","Organization was not found.")
 default:fail(c,500,"internal_error","Unable to list invitations.")
 }
}}

func currentMemberHandler(s *organization.Service)gin.HandlerFunc{return func(c *gin.Context){
 org,ok:=parseID(c,"orgID");if !ok{return}
 member,err:=s.CurrentMemberAuthorized(c.Request.Context(),currentUser(c),org)
 switch {
 case err==nil:respond(c,200,member)
 case errors.Is(err,organization.ErrNotFound):fail(c,404,"not_found","Active organization membership was not found.")
 default:fail(c,500,"internal_error","Unable to load your organization membership.")
 }
}}
