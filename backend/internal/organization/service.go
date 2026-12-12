package organization

import (
 "context"
 "crypto/rand"
 "encoding/base64"
 "errors"
 "net/mail"
 "regexp"
 "strings"
 "time"

 "github.com/google/uuid"
)

var ErrValidation = errors.New("validation failed")
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type Service struct { repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo:r} }
func (s *Service) Create(ctx context.Context,u uuid.UUID,n,slug string)(Organization,error) {
 n=strings.TrimSpace(n); slug=strings.ToLower(strings.TrimSpace(slug))
 if len(n)<2 || len(n)>120 || len(slug)>80 || !slugPattern.MatchString(slug) { return Organization{},ErrValidation }
 return s.repo.Create(ctx,u,n,slug)
}
func (s *Service) List(ctx context.Context,u uuid.UUID)([]Organization,error) { return s.repo.List(ctx,u) }
func (s *Service) Get(ctx context.Context,id uuid.UUID)(Organization,error) { return s.repo.Get(ctx,id) }
func (s *Service) Update(ctx context.Context,id uuid.UUID,n string)(Organization,error) {
 n=strings.TrimSpace(n); if len(n)<2 || len(n)>120 { return Organization{},ErrValidation }; return s.repo.Update(ctx,id,n)
}
func (s *Service) UpdateAuthorized(ctx context.Context,actor,org uuid.UUID,n string)(Organization,error) {
 n=strings.TrimSpace(n);if len(n)<2||len(n)>120{return Organization{},ErrValidation}
 return s.repo.UpdateAuthorized(ctx,actor,org,n)
}
func (s *Service) GetAuthorized(ctx context.Context,actor,org uuid.UUID)(Organization,error) { return s.repo.GetAuthorized(ctx,actor,org) }
func (s *Service) MembersAuthorized(ctx context.Context,actor,org uuid.UUID)([]Member,error) { return s.repo.MembersAuthorized(ctx,actor,org) }
func (s *Service) HasPermission(ctx context.Context,u,o uuid.UUID,p string)(bool,error) { return s.repo.HasPermission(ctx,u,o,p) }
func (s *Service) Members(ctx context.Context,o uuid.UUID)([]Member,error) { return s.repo.Members(ctx,o) }
func (s *Service) SetPermissions(ctx context.Context,actor,o,u uuid.UUID,ps []string) error {
 seen:=map[string]bool{}; for _,p:=range ps { if !AllowedPermissions[p] || seen[p] { return ErrValidation }; seen[p]=true }
 return s.repo.SetPermissions(ctx,actor,o,u,ps)
}
func (s *Service) RemoveMember(ctx context.Context,actor,o,u uuid.UUID) error { return s.repo.RemoveMember(ctx,actor,o,u) }
func (s *Service) Invite(ctx context.Context,o,by uuid.UUID,email string,ps []string)(Invitation,string,error) {
 email=strings.ToLower(strings.TrimSpace(email))
 parsedEmail,emailErr:=mail.ParseAddress(email);if emailErr!=nil||parsedEmail.Address!=email||parsedEmail.Name!=""||len(email)>254{return Invitation{},"",ErrValidation}
 seen:=map[string]bool{}; for _,p:=range ps { if !AllowedPermissions[p] || seen[p] { return Invitation{},"",ErrValidation }; seen[p]=true }
 raw:=make([]byte,32); if _,e:=rand.Read(raw); e!=nil { return Invitation{},"",e }
 token:=base64.RawURLEncoding.EncodeToString(raw)
 i,e:=s.repo.CreateInvitation(ctx,o,by,email,TokenHash(token),time.Now().UTC().Add(7*24*time.Hour),ps)
 return i,token,e
}
func (s *Service) AcceptInvitation(ctx context.Context,u uuid.UUID,email,token string) error {
 if len(token)<32 || len(token)>128 { return ErrInvalidInvitation }
 return s.repo.AcceptInvitation(ctx,u,strings.ToLower(strings.TrimSpace(email)),TokenHash(token))
}

func (s *Service) RevokeInvitation(ctx context.Context,actor,org,invitation uuid.UUID)error {
 return s.repo.RevokeInvitation(ctx,actor,org,invitation)
}

func (s *Service) InvitationsAuthorized(ctx context.Context,actor,org uuid.UUID)([]Invitation,error) {
 return s.repo.InvitationsAuthorized(ctx,actor,org)
}

func (s *Service) CurrentMemberAuthorized(ctx context.Context,actor,org uuid.UUID)(Member,error) {
 return s.repo.CurrentMemberAuthorized(ctx,actor,org)
}
