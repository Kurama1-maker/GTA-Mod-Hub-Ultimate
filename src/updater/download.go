package updater

import (
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "time"
)

func asset(ctx context.Context,r *Release,name string,w io.Writer,max int64) error {
 var raw string
 for _,a:=range r.Assets {if a.Name==name {if raw!="" {return fmt.Errorf("duplicate asset")};raw=a.URL}}
 expected:="https://github.com/Kurama1-maker/GTA-Mod-Hub-Ultimate/releases/download/"+url.PathEscape(r.Tag)+"/"+name
 if raw!=expected {return fmt.Errorf("unexpected asset URL")}
 c:=http.Client{Timeout:10*time.Minute,CheckRedirect:func(req *http.Request,via []*http.Request)error{
 if len(via)>5||req.URL.Scheme!="https"||(req.URL.Host!="github.com"&&req.URL.Host!="release-assets.githubusercontent.com"&&req.URL.Host!="objects.githubusercontent.com"){return fmt.Errorf("unsafe redirect")};return nil}}
 req,e:=http.NewRequestWithContext(ctx,"GET",raw,nil);if e!=nil{return e}
 resp,e:=c.Do(req);if e!=nil{return e};defer resp.Body.Close()
 if resp.StatusCode!=200{return fmt.Errorf("download status %d",resp.StatusCode)}
 n,e:=io.Copy(w,io.LimitReader(resp.Body,max+1));if e!=nil{return e};if n>max{return fmt.Errorf("asset too large")};return nil
}

func Stage(ctx context.Context,r *Release,current,dir string,key ed25519.PublicKey)(string,error){
 if r==nil||r.Draft||r.Prerelease{return "",fmt.Errorf("invalid release")}
 newer,e:=IsNewer(r.Tag,current);if e!=nil||!newer{return "",fmt.Errorf("not a newer release")}
 tmp,e:=os.MkdirTemp(dir,".modhub-update-");if e!=nil{return "",e}
 ok:=false;defer func(){if !ok{os.RemoveAll(tmp)}}()
 for _,a:=range []struct{name string;max int64}{{"manifest.json",65536},{"manifest.sig",64}}{
 f,e:=os.OpenFile(filepath.Join(tmp,a.name),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return "",e}
 e=asset(ctx,r,a.name,f,a.max);ce:=f.Close();if e!=nil{return "",e};if ce!=nil{return "",ce}
 }
 data,e:=os.ReadFile(filepath.Join(tmp,"manifest.json"));if e!=nil{return "",e}
 sig,e:=os.ReadFile(filepath.Join(tmp,"manifest.sig"));if e!=nil{return "",e}
 m,e:=VerifyManifest(data,sig,key);if e!=nil{return "",e}
 a,e:=version(m.Version);if e!=nil{return "",e};b,e:=version(r.Tag);if e!=nil||a!=b{return "",fmt.Errorf("version mismatch")}
 p:=filepath.Join(tmp,m.Asset)
 f,e:=os.OpenFile(p,os.O_CREATE|os.O_EXCL|os.O_RDWR,0600);if e!=nil{return "",e};defer f.Close()
 if e=asset(ctx,r,m.Asset,f,m.Size);e!=nil{return "",e}
 if _,e=f.Seek(0,0);e!=nil{return "",e};if e=VerifyAsset(f,m);e!=nil{return "",e}
 if e=f.Sync();e!=nil{return "",e};if e=f.Close();e!=nil{return "",e}
 ok=true;return p,nil
}
