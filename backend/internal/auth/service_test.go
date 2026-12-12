package auth
import("testing";"time";"github.com/google/uuid")
func TestJWTAccessAndRefreshTypes(t *testing.T){s:=NewService(nil,[]byte("0123456789abcdef0123456789abcdef"),15*time.Minute,24*time.Hour);uid:=uuid.New();access,e:=s.sign(uid,uuid.New(),"access",time.Now().Add(time.Minute));if e!=nil{t.Fatal(e)};got,e:=s.Authenticate(access);if e!=nil||got!=uid{t.Fatalf("got %s err %v",got,e)};if _,e=s.parse(access,"refresh");e==nil{t.Fatal("access accepted as refresh")}}
func TestJWTRejectsTampering(t *testing.T){s:=NewService(nil,[]byte("0123456789abcdef0123456789abcdef"),15*time.Minute,24*time.Hour);token,e:=s.sign(uuid.New(),uuid.New(),"access",time.Now().Add(time.Minute));if e!=nil{t.Fatal(e)};if _,e=s.Authenticate(token+"x");e==nil{t.Fatal("tampered token accepted")}}
