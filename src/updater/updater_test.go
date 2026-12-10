package updater
import ("testing";"crypto/ed25519";"crypto/sha256";"crypto/rand";"encoding/json";"fmt";"strings")
func TestVersions(t *testing.T){
 for _,c:=range []struct{a,b string;want bool}{{"v0.0.10","0.0.2",true},{"0.0.1","0.0.2",false},{"v1.0.0","1.0.0",false}}{
 got,e:=IsNewer(c.a,c.b);if e!=nil||got!=c.want{t.Fatalf("%v: %v %v",c,got,e)}
 }
 if _,e:=IsNewer("v1.0.0-beta","0.0.1");e==nil{t.Fatal("accepted prerelease")}
}
func TestSignedManifest(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 data:=[]byte("test executable")
 m:=Manifest{Version:"0.0.2",Asset:"GTA-Mod-Hub-Ultimate.exe",Size:int64(len(data)),SHA256:fmt.Sprintf("%x",sha256.Sum256(data))}
 raw,e:=json.Marshal(m);if e!=nil{t.Fatal(e)}
 sig:=ed25519.Sign(priv,raw)
 got,e:=VerifyManifest(raw,sig,pub);if e!=nil{t.Fatal(e)}
 if e=VerifyAsset(strings.NewReader(string(data)),got);e!=nil{t.Fatal(e)}
 if VerifyAsset(strings.NewReader("wrong"),got)==nil{t.Fatal("accepted wrong bytes")}
 if VerifyAsset(strings.NewReader(string(data)+"x"),got)==nil{t.Fatal("accepted oversized asset")}
 sig[0]^=1
 if _,e=VerifyManifest(raw,sig,pub);e==nil{t.Fatal("accepted invalid signature")}
}
