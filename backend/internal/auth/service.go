package auth

import (
    "context"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "errors"
    "net/mail"
    "strings"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrInvalidToken = errors.New("invalid or expired token")
var ErrValidation = errors.New("validation failed")
var ErrEmailNotVerified = errors.New("email address has not been verified")
var ErrInvalidVerificationToken = errors.New("verification token is invalid or expired")

type Service struct {
    repo *Repository
    activeKeyID string
    verificationKeys map[string][]byte
    issuer string
    accessTTL, refreshTTL time.Duration
}

type Claims struct {
    TokenType string `json:"token_type"`
    jwt.RegisteredClaims
}

func NewService(repo *Repository, secret []byte, accessTTL, refreshTTL time.Duration) *Service {
    return NewServiceWithKeys(repo, "legacy", map[string][]byte{"legacy": secret}, accessTTL, refreshTTL)
}

func NewServiceWithKeys(repo *Repository, active string, keys map[string][]byte, accessTTL, refreshTTL time.Duration) *Service {
    copied := make(map[string][]byte, len(keys))
    for id, key := range keys { copied[id] = append([]byte(nil), key...) }
    return &Service{repo: repo, activeKeyID: active, verificationKeys: copied, issuer: "ai-engineering-lab", accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// Register creates a pending account and returns a one-time verification token.
// The raw token is returned only to the delivery layer; only its SHA-256 hash is persisted.
func (s *Service) Register(ctx context.Context, email, name, password string) (User, string, error) {
    email = strings.ToLower(strings.TrimSpace(email))
    name = strings.TrimSpace(name)
    parsed, emailErr := mail.ParseAddress(email)
    if emailErr != nil || parsed.Address != email || parsed.Name != "" || len(email) > 254 ||
        len(name) < 2 || len(name) > 100 || len(password) < 10 || len(password) > 72 {
        return User{}, "", ErrValidation
    }
    passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil { return User{}, "", err }
    raw := make([]byte, 32)
    if _, err = rand.Read(raw); err != nil { return User{}, "", err }
    token := base64.RawURLEncoding.EncodeToString(raw)
    digest := sha256.Sum256([]byte(token))
    user, err := s.repo.CreateUserWithVerificationToken(ctx, uuid.New(), email, name, string(passwordHash), digest[:], time.Now().UTC().Add(24*time.Hour))
    if err != nil { return User{}, "", err }
    return user, token, nil
}


func (s *Service) ResendVerification(ctx context.Context, email string) (User, string, bool, error) {
    email = strings.ToLower(strings.TrimSpace(email))
    parsed, err := mail.ParseAddress(email)
    if err != nil || parsed.Address != email || parsed.Name != "" || len(email) > 254 {
        return User{}, "", false, ErrValidation
    }
    raw := make([]byte, 32)
    if _, err = rand.Read(raw); err != nil { return User{}, "", false, err }
    token := base64.RawURLEncoding.EncodeToString(raw)
    digest := sha256.Sum256([]byte(token))
    user, created, err := s.repo.CreateVerificationTokenForEmail(ctx, email, digest[:], time.Now().UTC().Add(24*time.Hour))
    if err != nil || !created { return User{}, "", false, err }
    return user, token, true, nil
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
    if len(token) < 32 || len(token) > 128 { return ErrInvalidVerificationToken }
    digest := sha256.Sum256([]byte(token))
    return s.repo.VerifyEmailToken(ctx, digest[:])
}

func (s *Service) Login(ctx context.Context, email, password string) (User, TokenPair, error) {
    user, passwordHash, err := s.repo.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
    if errors.Is(err, ErrNotFound) { return User{}, TokenPair{}, ErrInvalidCredentials }
    if err != nil { return User{}, TokenPair{}, err }
    if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) != nil {
        return User{}, TokenPair{}, ErrInvalidCredentials
    }
    if user.EmailVerifiedAt == nil { return User{}, TokenPair{}, ErrEmailNotVerified }
    tokens, err := s.issue(ctx, user)
    return user, tokens, err
}

func (s *Service) issue(ctx context.Context, user User) (TokenPair, error) {
    now := time.Now().UTC()
    access, err := s.sign(user.ID, uuid.New(), "access", now.Add(s.accessTTL))
    if err != nil { return TokenPair{}, err }
    jti := uuid.New()
    expiry := now.Add(s.refreshTTL)
    refresh, err := s.sign(user.ID, jti, "refresh", expiry)
    if err != nil { return TokenPair{}, err }
    if err = s.repo.CreateRefreshSession(ctx, user.ID, jti, expiry); err != nil { return TokenPair{}, err }
    return TokenPair{access, refresh, "Bearer", int64(s.accessTTL.Seconds())}, nil
}

func (s *Service) sign(userID, jti uuid.UUID, tokenType string, expiry time.Time) (string, error) {
    key, ok := s.verificationKeys[s.activeKeyID]
    if !ok || len(key) < 32 || s.activeKeyID == "" { return "", errors.New("active JWT signing key is not configured") }
    claims := Claims{tokenType, jwt.RegisteredClaims{
        Issuer: s.issuer, Subject: userID.String(), ID: jti.String(),
        IssuedAt: jwt.NewNumericDate(time.Now().UTC()), ExpiresAt: jwt.NewNumericDate(expiry),
        NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Second).UTC()),
    }}
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    token.Header["kid"] = s.activeKeyID
    return token.SignedString(key)
}

func (s *Service) parse(raw, expectedType string) (Claims, error) {
    claims := Claims{}
    token, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
        if token.Method.Alg() != jwt.SigningMethodHS256.Alg() { return nil, ErrInvalidToken }
        kid, ok := token.Header["kid"].(string)
        if !ok || kid == "" { return nil, ErrInvalidToken }
        key, ok := s.verificationKeys[kid]
        if !ok || len(key) < 32 { return nil, ErrInvalidToken }
        return key, nil
    }, jwt.WithIssuer(s.issuer), jwt.WithIssuedAt(), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
    if err != nil || token == nil || !token.Valid || claims.TokenType != expectedType { return Claims{}, ErrInvalidToken }
    if _, err = uuid.Parse(claims.Subject); err != nil { return Claims{}, ErrInvalidToken }
    if _, err = uuid.Parse(claims.ID); err != nil { return Claims{}, ErrInvalidToken }
    return claims, nil
}

func (s *Service) Authenticate(raw string) (uuid.UUID, error) {
    claims, err := s.parse(raw, "access")
    if err != nil { return uuid.Nil, err }
    return uuid.Parse(claims.Subject)
}

func (s *Service) Refresh(ctx context.Context, raw string) (TokenPair, error) {
    claims, err := s.parse(raw, "refresh")
    if err != nil { return TokenPair{}, err }
    oldJTI, _ := uuid.Parse(claims.ID)
    userID := uuid.MustParse(claims.Subject)
    newJTI := uuid.New()
    expiry := time.Now().UTC().Add(s.refreshTTL)
    refresh, err := s.sign(userID, newJTI, "refresh", expiry)
    if err != nil { return TokenPair{}, err }
    userID, err = s.repo.RotateRefreshSession(ctx, oldJTI, newJTI, expiry)
    if errors.Is(err, ErrNotFound) { return TokenPair{}, ErrInvalidToken }
    if err != nil { return TokenPair{}, err }
    access, err := s.sign(userID, uuid.New(), "access", time.Now().UTC().Add(s.accessTTL))
    if err != nil { return TokenPair{}, err }
    return TokenPair{access, refresh, "Bearer", int64(s.accessTTL.Seconds())}, nil
}

func (s *Service) Logout(ctx context.Context, raw string) error {
    claims, err := s.parse(raw, "refresh")
    if err != nil { return ErrInvalidToken }
    jti, _ := uuid.Parse(claims.ID)
    return s.repo.RevokeRefreshSession(ctx, jti)
}

func (s *Service) Me(ctx context.Context, id uuid.UUID) (User, error) { return s.repo.GetUserByID(ctx, id) }

func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, name string) (User, error) {
    name = strings.TrimSpace(name)
    if len(name) < 2 || len(name) > 100 { return User{}, ErrValidation }
    return s.repo.UpdateProfile(ctx, id, name)
}
