package updater

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"
)

const ReleaseAPI = "https://api.github.com/repos/Kurama1-maker/GTA-Mod-Hub-Ultimate/releases/latest"

type Release struct {
 Tag string `json:"tag_name"`
 Draft bool `json:"draft"`
 Prerelease bool `json:"prerelease"`
 Assets []struct {
 Name string `json:"name"`
 URL string `json:"browser_download_url"`
 } `json:"assets"`
}

func version(s string) ([3]uint64,error) {
 var v [3]uint64
 p:=strings.Split(strings.TrimPrefix(s,"v"),".")
 if len(p)!=3 {return v,fmt.Errorf("invalid version: %s",s)}
 for i,x:=range p {
 if x=="" || (len(x)>1 && x[0]=='0') {return v,fmt.Errorf("invalid version")}
 for _,c:=range x {if c<'0'||c>'9' {return v,fmt.Errorf("invalid version")}}
 n,e:=strconv.ParseUint(x,10,64);if e!=nil{return v,e};v[i]=n
 }
 return v,nil
}

func IsNewer(candidate,current string)(bool,error){
 a,e:=version(candidate);if e!=nil{return false,e}
 b,e:=version(current);if e!=nil{return false,e}
 for i:=range a {if a[i]!=b[i]{return a[i]>b[i],nil}}
 return false,nil
}

func Latest(ctx context.Context,current string)(*Release,error){
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,ReleaseAPI,nil);if e!=nil{return nil,e}
 req.Header.Set("Accept","application/vnd.github+json")
 req.Header.Set("User-Agent","GTA-Mod-Hub-Ultimate")
 client:=http.Client{Timeout:20*time.Second}
 resp,e:=client.Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
 if resp.StatusCode==404{return nil,nil}
 if resp.StatusCode!=200{return nil,fmt.Errorf("GitHub status %d",resp.StatusCode)}
 var r Release
 if e=json.NewDecoder(io.LimitReader(resp.Body,2<<20)).Decode(&r);e!=nil{return nil,e}
 if r.Draft||r.Prerelease{return nil,nil}
 newer,e:=IsNewer(r.Tag,current);if e!=nil||!newer{return nil,e}
 return &r,nil
}
