package auth
import("context";"errors";"time";"github.com/google/uuid";"github.com/jackc/pgx/v5";"github.com/jackc/pgx/v5/pgconn";"github.com/jackc/pgx/v5/pgxpool")
var ErrNotFound=errors.New("record not found")
var ErrConflict=errors.New("record already exists")
type Repository struct{db *pgxpool.Pool}
func NewRepository(db *pgxpool.Pool)*Repository{return &Repository{db:db}}
func(r *Repository)CreateUser(ctx context.Context,id uuid.UUID,email,name,hash string)(User,error){var u User;e:=r.db.QueryRow(ctx,`INSERT INTO users(id,email,display_name,password_hash) VALUES($1,$2,$3,$4) RETURNING id,email,display_name,created_at,updated_at`,id,email,name,hash).Scan(&u.ID,&u.Email,&u.DisplayName,&u.CreatedAt,&u.UpdatedAt);var pe *pgconn.PgError;if errors.As(e,&pe)&&pe.Code=="23505"{return User{},ErrConflict};return u,e}
func(r *Repository)GetUserByEmail(ctx context.Context,email string)(User,string,error){var u User;var hash string;e:=r.db.QueryRow(ctx,`SELECT id,email,display_name,password_hash,created_at,updated_at FROM users WHERE email=$1`,email).Scan(&u.ID,&u.Email,&u.DisplayName,&hash,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},"",ErrNotFound};return u,hash,e}
func(r *Repository)GetUserByID(ctx context.Context,id uuid.UUID)(User,error){var u User;e:=r.db.QueryRow(ctx,`SELECT id,email,display_name,created_at,updated_at FROM users WHERE id=$1`,id).Scan(&u.ID,&u.Email,&u.DisplayName,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},ErrNotFound};return u,e}
func(r *Repository)UpdateProfile(ctx context.Context,id uuid.UUID,name string)(User,error){var u User;e:=r.db.QueryRow(ctx,`UPDATE users SET display_name=$2,updated_at=NOW() WHERE id=$1 RETURNING id,email,display_name,created_at,updated_at`,id,name).Scan(&u.ID,&u.Email,&u.DisplayName,&u.CreatedAt,&u.UpdatedAt);if errors.Is(e,pgx.ErrNoRows){return User{},ErrNotFound};return u,e}
func(r *Repository)CreateRefreshSession(ctx context.Context,user,jti uuid.UUID,expiry time.Time)error{_,e:=r.db.Exec(ctx,`INSERT INTO refresh_sessions(jti,user_id,expires_at) VALUES($1,$2,$3)`,jti,user,expiry);return e}
func(r *Repository)RevokeRefreshSession(ctx context.Context,jti uuid.UUID)error{_,e:=r.db.Exec(ctx,`UPDATE refresh_sessions SET revoked_at=NOW() WHERE jti=$1 AND revoked_at IS NULL`,jti);return e}
func(r *Repository)RotateRefreshSession(ctx context.Context,oldJTI,newJTI uuid.UUID,expiry time.Time)(uuid.UUID,error){
 tx,e:=r.db.Begin(ctx);if e!=nil{return uuid.Nil,e};defer tx.Rollback(ctx)
 // Lock and validate the existing session first. The replacement row must exist
 // before replaced_by is written because PostgreSQL enforces the self-FK immediately.
 var user uuid.UUID
 e=tx.QueryRow(ctx,`SELECT user_id FROM refresh_sessions WHERE jti=$1 AND revoked_at IS NULL AND expires_at>NOW() FOR UPDATE`,oldJTI).Scan(&user)
 if errors.Is(e,pgx.ErrNoRows){return uuid.Nil,ErrNotFound};if e!=nil{return uuid.Nil,e}
 if _,e=tx.Exec(ctx,`INSERT INTO refresh_sessions(jti,user_id,expires_at) VALUES($1,$2,$3)`,newJTI,user,expiry);e!=nil{return uuid.Nil,e}
 tag,e:=tx.Exec(ctx,`UPDATE refresh_sessions SET revoked_at=NOW(),replaced_by=$2 WHERE jti=$1 AND revoked_at IS NULL`,oldJTI,newJTI)
 if e!=nil{return uuid.Nil,e};if tag.RowsAffected()!=1{return uuid.Nil,ErrNotFound}
 if e=tx.Commit(ctx);e!=nil{return uuid.Nil,e};return user,nil
}