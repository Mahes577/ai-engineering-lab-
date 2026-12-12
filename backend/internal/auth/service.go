package auth

import (
 "context"
 "errors"
 "net/mail"
 "strings"
 "time"
 "github.com/golang-jwt/jwt/v5"
 "github.com/google/uuid"
 "golang.org/x/crypto/bcrypt"
)
var ErrInvalidCredentials=errors.New("invalid email or password")
var ErrInvalidToken=errors.New("invalid or expired token")
var ErrValidation=errors.New("validation failed")
type Service struct { repo *Repository; activeKeyID string; verificationKeys map[string][]byte; issuer string; accessTTL,refreshTTL time.Duration }
type Claims struct { TokenType string `json:"token_type"`; jwt.RegisteredClaims }
func NewService(repo *Repository,secret []byte,a,r time.Duration)*Service{return NewServiceWithKeys(repo,"legacy",map[string][]byte{"legacy":secret},a,r)}
func NewServiceWithKeys(repo *Repository,active string,keys map[string][]byte,a,r time.Duration)*Service{cp:=make(map[string][]byte,len(keys));for id,k:=range keys{cp[id]=append([]byte(nil),k...)};return &Service{repo:repo,activeKeyID:active,verificationKeys:cp,issuer:"ai-engineering-lab",accessTTL:a,refreshTTL:r}}
func(s *Service)Register(ctx context.Context,email,name,password string)(User,TokenPair,error){
 email=strings.ToLower(strings.TrimSpace(email));name=strings.TrimSpace(name)
 parsedEmail,emailErr:=mail.ParseAddress(email);if emailErr!=nil||parsedEmail.Address!=email||parsedEmail.Name!=""||len(email)>254||len(name)<2||len(name)>100||len(password)<10||len(password)>72{return User{},TokenPair{},ErrValidation}
 hash,e:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost);if e!=nil{return User{},TokenPair{},e}
 now:=time.Now().UTC();uid,jti:=uuid.New(),uuid.New();expiry:=now.Add(s.refreshTTL)
 access,e:=s.sign(uid,uuid.New(),"access",now.Add(s.accessTTL));if e!=nil{return User{},TokenPair{},e}
 refresh,e:=s.sign(uid,jti,"refresh",expiry);if e!=nil{return User{},TokenPair{},e}
 u,e:=s.repo.CreateUserWithRefreshSession(ctx,uid,email,name,string(hash),jti,expiry);if e!=nil{return User{},TokenPair{},e}
 return u,TokenPair{access,refresh,"Bearer",int64(s.accessTTL.Seconds())},nil
}
func(s *Service)Login(ctx context.Context,email,password string)(User,TokenPair,error){
 u,hash,e:=s.repo.GetUserByEmail(ctx,strings.ToLower(strings.TrimSpace(email)))
 if errors.Is(e,ErrNotFound){return User{},TokenPair{},ErrInvalidCredentials};if e!=nil{return User{},TokenPair{},e}
 if bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))!=nil{return User{},TokenPair{},ErrInvalidCredentials}
 t,e:=s.issue(ctx,u);return u,t,e
}
func(s *Service)issue(ctx context.Context,u User)(TokenPair,error){now:=time.Now().UTC();a,e:=s.sign(u.ID,uuid.New(),"access",now.Add(s.accessTTL));if e!=nil{return TokenPair{},e};j:=uuid.New();expiry:=now.Add(s.refreshTTL);r,e:=s.sign(u.ID,j,"refresh",expiry);if e!=nil{return TokenPair{},e};if e=s.repo.CreateRefreshSession(ctx,u.ID,j,expiry);e!=nil{return TokenPair{},e};return TokenPair{a,r,"Bearer",int64(s.accessTTL.Seconds())},nil}
func(s *Service)sign(uid,jti uuid.UUID,typ string,expiry time.Time)(string,error){key,ok:=s.verificationKeys[s.activeKeyID];if !ok||len(key)<32||s.activeKeyID==""{return "",errors.New("active JWT signing key is not configured")};c:=Claims{typ,jwt.RegisteredClaims{Issuer:s.issuer,Subject:uid.String(),ID:jti.String(),IssuedAt:jwt.NewNumericDate(time.Now().UTC()),ExpiresAt:jwt.NewNumericDate(expiry),NotBefore:jwt.NewNumericDate(time.Now().Add(-time.Second).UTC())}};t:=jwt.NewWithClaims(jwt.SigningMethodHS256,c);t.Header["kid"]=s.activeKeyID;return t.SignedString(key)}
func(s *Service)parse(raw,typ string)(Claims,error){c:=Claims{};t,e:=jwt.ParseWithClaims(raw,&c,func(t *jwt.Token)(any,error){if t.Method.Alg()!=jwt.SigningMethodHS256.Alg(){return nil,ErrInvalidToken};kid,ok:=t.Header["kid"].(string);if !ok||kid==""{return nil,ErrInvalidToken};key,ok:=s.verificationKeys[kid];if !ok||len(key)<32{return nil,ErrInvalidToken};return key,nil},jwt.WithIssuer(s.issuer),jwt.WithIssuedAt(),jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}));if e!=nil||t==nil||!t.Valid||c.TokenType!=typ{return Claims{},ErrInvalidToken};if _,e=uuid.Parse(c.Subject);e!=nil{return Claims{},ErrInvalidToken};if _,e=uuid.Parse(c.ID);e!=nil{return Claims{},ErrInvalidToken};return c,nil}
func(s *Service)Authenticate(raw string)(uuid.UUID,error){c,e:=s.parse(raw,"access");if e!=nil{return uuid.Nil,e};return uuid.Parse(c.Subject)}
func(s *Service)Refresh(ctx context.Context,raw string)(TokenPair,error){c,e:=s.parse(raw,"refresh");if e!=nil{return TokenPair{},e};old,_:=uuid.Parse(c.ID);uid:=uuid.MustParse(c.Subject);newJTI:=uuid.New();expiry:=time.Now().UTC().Add(s.refreshTTL);refresh,e:=s.sign(uid,newJTI,"refresh",expiry);if e!=nil{return TokenPair{},e};uid,e=s.repo.RotateRefreshSession(ctx,old,newJTI,expiry);if errors.Is(e,ErrNotFound){return TokenPair{},ErrInvalidToken};if e!=nil{return TokenPair{},e};access,e:=s.sign(uid,uuid.New(),"access",time.Now().UTC().Add(s.accessTTL));if e!=nil{return TokenPair{},e};return TokenPair{access,refresh,"Bearer",int64(s.accessTTL.Seconds())},nil}
func(s *Service)Logout(ctx context.Context,raw string)error{c,e:=s.parse(raw,"refresh");if e!=nil{return ErrInvalidToken};j,_:=uuid.Parse(c.ID);return s.repo.RevokeRefreshSession(ctx,j)}
func(s *Service)Me(ctx context.Context,id uuid.UUID)(User,error){return s.repo.GetUserByID(ctx,id)}
func(s *Service)UpdateProfile(ctx context.Context,id uuid.UUID,name string)(User,error){name=strings.TrimSpace(name);if len(name)<2||len(name)>100{return User{},ErrValidation};return s.repo.UpdateProfile(ctx,id,name)}
