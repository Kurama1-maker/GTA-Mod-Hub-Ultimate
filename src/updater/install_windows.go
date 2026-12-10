//go:build windows

package updater

import (
 "crypto/ed25519"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "time"
)

// Replace runs in a separate native helper after the main application exits.
// The caller supplies the trusted embedded key and installed version.
func Replace(target,staged,current string,key ed25519.PublicKey) error {
 target,e:=filepath.Abs(target);if e!=nil{return e}
 staged,e=filepath.Abs(staged);if e!=nil{return e}
 dir:=filepath.Dir(staged)
 if filepath.Dir(dir)!=filepath.Dir(target)||filepath.Base(staged)!="GTA-Mod-Hub-Ultimate.exe"||filepath.Base(target)!="GTA-Mod-Hub-Ultimate.exe"{return fmt.Errorf("unexpected update paths")}
 data,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));if e!=nil{return e}
 sig,e:=os.ReadFile(filepath.Join(dir,"manifest.sig"));if e!=nil{return e}
 m,e:=VerifyManifest(data,sig,key);if e!=nil{return e}
 newer,e:=IsNewer(m.Version,current);if e!=nil||!newer{return fmt.Errorf("not a newer version")}
 f,e:=os.Open(staged);if e!=nil{return e}
 e=VerifyAsset(f,m);f.Close();if e!=nil{return e}
 backup:=target+".previous"
 if _,e=os.Stat(backup);!os.IsNotExist(e){return fmt.Errorf("previous backup exists; review before updating")}
 for i:=0;i<60;i++{
 e=os.Rename(target,backup);if e==nil{break};time.Sleep(500*time.Millisecond)
 }
 if e!=nil{return fmt.Errorf("cannot back up executable: %w",e)}
 restore:=func(cause error)error{
 if err:=os.Rename(backup,target);err!=nil{return fmt.Errorf("%v; restore failed: %v; backup: %s",cause,err,backup)}
 return cause
 }
 if e=os.Rename(staged,target);e!=nil{return restore(e)}
 cmd:=exec.Command(target);cmd.Dir=filepath.Dir(target)
 if e=cmd.Start();e!=nil{
 if err:=os.Rename(target,staged);err!=nil{return fmt.Errorf("restart failed: %v; backup: %s",e,backup)}
 return restore(e)
 }
 return nil
}
