package auth
import("context";"errors";"time";"github.com/google/uuid";"github.com/jackc/pgx/v5";"github.com/jackc/pgx/v5/pgconn";"github.com/jackc/pgx/v5/pgxpool")
var ErrNotFound=errors.New("record not found")
var ErrConflict=errors.New("record already exists")
type Repository struct{db *pgxpool.Pool}
func NewRepository(db *pgxpool.Pool)*Repository{return &Repository{db:db}}
func(r *Repository)CreateUser(ctx context.Context,id uuid.UUID,email,name,hash string)(User,error){var u User;e:=r.db.QueryRow(ctx,`INSERT INTO users(id,email,display_name,password_hash) VALUES($1,$2,$3,$4) RETURNING id,email,display_name,email_verified_at,created_at,updated_at`,id,email,name,hash).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt);var pe *pgconn.PgError;if errors.As(e,&pe)&&pe.Code=="23505"{return User{},ErrConflict};return u,e}

func(r *Repository)CreateUserWithVerificationToken(ctx context.Context,id uuid.UUID,email,name,hash string,tokenHash []byte,expiry time.Time)(User,error){
 tx,e:=r.db.Begin(ctx);if e!=nil{return User{},e};defer tx.Rollback(ctx)
 var u User
 e=tx.QueryRow(ctx,`INSERT INTO users(id,email,display_name,password_hash) VALUES($1,$2,$3,$4) RETURNING id,email,display_name,email_verified_at,created_at,updated_at`,id,email,name,hash).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt)
 var pe *pgconn.PgError;if errors.As(e,&pe)&&pe.Code=="23505"{return User{},ErrConflict};if e!=nil{return User{},e}
 if _,e=tx.Exec(ctx,`INSERT INTO email_verification_tokens(id,user_id,token_hash,expires_at) VALUES($1,$2,$3,$4)`,uuid.New(),id,tokenHash,expiry);e!=nil{return User{},e}
 if e=tx.Commit(ctx);e!=nil{return User{},e};return u,nil
}


func(r *Repository)CreateVerificationTokenForEmail(ctx context.Context,email string,tokenHash []byte,expiry time.Time)(User,bool,error){
 tx,e:=r.db.Begin(ctx);if e!=nil{return User{},false,e};defer tx.Rollback(ctx)
 var u User
 e=tx.QueryRow(ctx,`SELECT id,email,display_name,email_verified_at,created_at,updated_at FROM users WHERE email=$1 FOR UPDATE`,email).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt)
 if errors.Is(e,pgx.ErrNoRows){return User{},false,nil};if e!=nil{return User{},false,e}
 if u.EmailVerifiedAt!=nil{return User{},false,nil}
 if _,e=tx.Exec(ctx,`UPDATE email_verification_tokens SET revoked_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL AND revoked_at IS NULL`,u.ID);e!=nil{return User{},false,e}
 if _,e=tx.Exec(ctx,`INSERT INTO email_verification_tokens(id,user_id,token_hash,expires_at) VALUES($1,$2,$3,$4)`,uuid.New(),u.ID,tokenHash,expiry);e!=nil{return User{},false,e}
 if e=tx.Commit(ctx);e!=nil{return User{},false,e};return u,true,nil
}

func(r *Repository)VerifyEmailToken(ctx context.Context,tokenHash []byte)error{
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 // Keep the lock order consistent with CreateVerificationTokenForEmail:
 // lock the user first, then the token rows. This avoids a user/token
 // deadlock when verification races with a resend request.
 var userID uuid.UUID
 e=tx.QueryRow(ctx,`SELECT user_id FROM email_verification_tokens WHERE token_hash=$1`,tokenHash).Scan(&userID)
 if errors.Is(e,pgx.ErrNoRows){return ErrInvalidVerificationToken};if e!=nil{return e}
 var lockedUser uuid.UUID
 e=tx.QueryRow(ctx,`SELECT id FROM users WHERE id=$1 FOR UPDATE`,userID).Scan(&lockedUser)
 if errors.Is(e,pgx.ErrNoRows){return ErrInvalidVerificationToken};if e!=nil{return e}
 var id uuid.UUID
 e=tx.QueryRow(ctx,`SELECT id FROM email_verification_tokens WHERE token_hash=$1 AND user_id=$2 AND consumed_at IS NULL AND revoked_at IS NULL AND expires_at>NOW() FOR UPDATE`,tokenHash,userID).Scan(&id)
 if errors.Is(e,pgx.ErrNoRows){return ErrInvalidVerificationToken};if e!=nil{return e}
 if _,e=tx.Exec(ctx,`UPDATE users SET email_verified_at=COALESCE(email_verified_at,NOW()),updated_at=NOW() WHERE id=$1`,userID);e!=nil{return e}
 if _,e=tx.Exec(ctx,`UPDATE email_verification_tokens SET consumed_at=NOW() WHERE id=$1`,id);e!=nil{return e}
 if _,e=tx.Exec(ctx,`UPDATE email_verification_tokens SET revoked_at=NOW() WHERE user_id=$1 AND id<>$2 AND consumed_at IS NULL AND revoked_at IS NULL`,userID,id);e!=nil{return e}
 return tx.Commit(ctx)
}

func(r *Repository)CreateUserWithRefreshSession(ctx context.Context,id uuid.UUID,email,name,hash string,jti uuid.UUID,expiry time.Time)(User,error){
 tx,e:=r.db.Begin(ctx);if e!=nil{return User{},e};defer tx.Rollback(ctx)
 var u User
 e=tx.QueryRow(ctx,`INSERT INTO users(id,email,display_name,password_hash) VALUES($1,$2,$3,$4) RETURNING id,email,display_name,created_at,updated_at`,id,email,name,hash).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt)
 var pe *pgconn.PgError;if errors.As(e,&pe)&&pe.Code=="23505"{return User{},ErrConflict};if e!=nil{return User{},e}
 if _,e=tx.Exec(ctx,`INSERT INTO refresh_sessions(jti,user_id,expires_at) VALUES($1,$2,$3)`,jti,id,expiry);e!=nil{return User{},e}
 if e=tx.Commit(ctx);e!=nil{return User{},e};return u,nil
}
func(r *Repository)GetUserByEmail(ctx context.Context,email string)(User,string,error){var u User;var hash string;e:=r.db.QueryRow(ctx,`SELECT id,email,display_name,email_verified_at,password_hash,created_at,updated_at FROM users WHERE email=$1`,email).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&hash,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},"",ErrNotFound};return u,hash,e}
func(r *Repository)GetUserByID(ctx context.Context,id uuid.UUID)(User,error){var u User;e:=r.db.QueryRow(ctx,`SELECT id,email,display_name,email_verified_at,created_at,updated_at FROM users WHERE id=$1`,id).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},ErrNotFound};return u,e}
func(r *Repository)UpdateProfile(ctx context.Context,id uuid.UUID,name string)(User,error){var u User;e:=r.db.QueryRow(ctx,`UPDATE users SET display_name=$2,updated_at=NOW() WHERE id=$1 RETURNING id,email,display_name,email_verified_at,created_at,updated_at`,id,name).Scan(&u.ID,&u.Email,&u.DisplayName,&u.EmailVerifiedAt,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},ErrNotFound};return u,e}
func(r *Repository)CreateRefreshSession(ctx context.Context,user,jti uuid.UUID,expiry time.Time)error{_,e:=r.db.Exec(ctx,`INSERT INTO refresh_sessions(jti,user_id,expires_at) VALUES($1,$2,$3)`,jti,user,expiry);return e}
func(r *Repository)RevokeRefreshSession(ctx context.Context,jti uuid.UUID)error{
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer tx.Rollback(ctx)
 var found uuid.UUID
 e=tx.QueryRow(ctx,`SELECT jti FROM refresh_sessions WHERE jti=$1 FOR UPDATE`,jti).Scan(&found)
 if errors.Is(e,pgx.ErrNoRows){return nil};if e!=nil{return e}
 // Logging out with an older rotated token must revoke its entire descendant
 // chain too, otherwise another tab can keep the session alive.
 _,e=tx.Exec(ctx,`
WITH RECURSIVE family(jti) AS (
 SELECT jti FROM refresh_sessions WHERE jti=$1
 UNION ALL
 SELECT s.replaced_by
 FROM refresh_sessions s JOIN family f ON s.jti=f.jti
 WHERE s.replaced_by IS NOT NULL
)
UPDATE refresh_sessions
SET revoked_at=COALESCE(revoked_at,NOW())
WHERE jti IN (SELECT jti FROM family)`,jti)
 if e!=nil{return e}
 return tx.Commit(ctx)
}
func(r *Repository)RotateRefreshSession(ctx context.Context,oldJTI,newJTI uuid.UUID,expiry time.Time)(uuid.UUID,error){
 tx,e:=r.db.Begin(ctx);if e!=nil{return uuid.Nil,e};defer tx.Rollback(ctx)
 // Lock the presented session so simultaneous refresh attempts serialize.
 // A previously rotated token being presented again is a replay signal: revoke
 // every still-active descendant in that token chain before rejecting the request.
 var user uuid.UUID
 var revokedAt *time.Time
 var wasRotated bool
 var sessionExpiry time.Time
 e=tx.QueryRow(ctx,`SELECT user_id,revoked_at,(replaced_by IS NOT NULL),expires_at FROM refresh_sessions rs WHERE jti=$1 AND EXISTS(SELECT 1 FROM users u WHERE u.id=rs.user_id AND u.email_verified_at IS NOT NULL) FOR UPDATE`,oldJTI).Scan(&user,&revokedAt,&wasRotated,&sessionExpiry)
 if errors.Is(e,pgx.ErrNoRows){return uuid.Nil,ErrNotFound};if e!=nil{return uuid.Nil,e}
 if revokedAt!=nil {
  if wasRotated {
   _,e=tx.Exec(ctx,`
WITH RECURSIVE descendants(jti) AS (
 SELECT replaced_by FROM refresh_sessions WHERE jti=$1 AND replaced_by IS NOT NULL
 UNION ALL
 SELECT s.replaced_by
 FROM refresh_sessions s JOIN descendants d ON s.jti=d.jti
 WHERE s.replaced_by IS NOT NULL
)
UPDATE refresh_sessions
SET revoked_at=COALESCE(revoked_at,NOW())
WHERE jti IN (SELECT jti FROM descendants)`,oldJTI)
   if e!=nil{return uuid.Nil,e}
   if e=tx.Commit(ctx);e!=nil{return uuid.Nil,e}
  }
  return uuid.Nil,ErrNotFound
 }
 if !sessionExpiry.After(time.Now().UTC()){return uuid.Nil,ErrNotFound}
 // Insert the replacement before setting replaced_by because PostgreSQL
 // enforces the self-referential foreign key immediately.
 if _,e=tx.Exec(ctx,`INSERT INTO refresh_sessions(jti,user_id,expires_at) VALUES($1,$2,$3)`,newJTI,user,expiry);e!=nil{return uuid.Nil,e}
 tag,e:=tx.Exec(ctx,`UPDATE refresh_sessions SET revoked_at=NOW(),replaced_by=$2 WHERE jti=$1 AND revoked_at IS NULL`,oldJTI,newJTI)
 if e!=nil{return uuid.Nil,e};if tag.RowsAffected()!=1{return uuid.Nil,ErrNotFound}
 if e=tx.Commit(ctx);e!=nil{return uuid.Nil,e};return user,nil
}