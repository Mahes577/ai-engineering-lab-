package organization
import("context";"crypto/rand";"encoding/base64";"errors";"net/mail";"regexp";"strings";"time";"github.com/google/uuid")
var ErrValidation=errors.New("validation failed")
var slugPattern=regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
type Service struct{repo *Repository}
func NewService(r *Repository)*Service{return &Service{repo:r}}
func(s *Service)Create(ctx context.Context,creator uuid.UUID,name,slug string)(Organization,error){name=strings.TrimSpace(name);slug=strings.ToLower(strings.TrimSpace(slug));if len(name)<2||len(name)>120||len(slug)>80||!slugPattern.MatchString(slug){return Organization{},ErrValidation};return s.repo.Create(ctx,creator,name,slug)}
func(s *Service)List(ctx context.Context,user uuid.UUID)([]Organization,error){return s.repo.List(ctx,user)}
func(s *Service)Get(ctx context.Context,id uuid.UUID)(Organization,error){return s.repo.Get(ctx,id)}
func(s *Service)Update(ctx context.Context,id uuid.UUID,name string)(Organization,error){name=strings.TrimSpace(name);if len(name)<2||len(name)>120{return Organization{},ErrValidation};return s.repo.Update(ctx,id,name)}
func(s *Service)HasPermission(ctx context.Context,user,org uuid.UUID,p string)(bool,error){return s.repo.HasPermission(ctx,user,org,p)}
func(s *Service)Members(ctx context.Context,org uuid.UUID)([]Member,error){return s.repo.Members(ctx,org)}
func(s *Service)SetPermissions(ctx context.Context,org,user uuid.UUID,perms []string)error{seen:=map[string]bool{};for _,p:=range perms{if !AllowedPermissions[p]||seen[p]{return ErrValidation};seen[p]=true};return s.repo.SetPermissions(ctx,org,user,perms)}
func(s *Service)RemoveMember(ctx context.Context,org,user uuid.UUID)error{return s.repo.RemoveMember(ctx,org,user)}
func(s *Service)Invite(ctx context.Context,org,inviter uuid.UUID,email string,perms []string)(Invitation,string,error){email=strings.ToLower(strings.TrimSpace(email));if _,e:=mail.ParseAddress(email);e!=nil||len(email)>254{return Invitation{},"",ErrValidation};seen:=map[string]bool{};for _,p:=range perms{if !AllowedPermissions[p]||seen[p]{return Invitation{},"",ErrValidation};seen[p]=true};raw:=make([]byte,32);if _,e:=rand.Read(raw);e!=nil{return Invitation{},"",e};token:=base64.RawURLEncoding.EncodeToString(raw);i,e:=s.repo.CreateInvitation(ctx,org,inviter,email,TokenHash(token),time.Now().UTC().Add(7*24*time.Hour),perms);return i,token,e}
func(s *Service)AcceptInvitation(ctx context.Context,user uuid.UUID,email,token string)error{if len(token)<32||len(token)>128{return ErrInvalidInvitation};return s.repo.AcceptInvitation(ctx,user,strings.ToLower(strings.TrimSpace(email)),TokenHash(token))}
