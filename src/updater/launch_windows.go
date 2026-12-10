//go:build windows

package updater

import (
 "os"
 "os/exec"
 "path/filepath"
 "io"
)

// LaunchHelper copies the currently running trusted executable into the staging
// directory. The application must dispatch --apply-update to Replace using its
// embedded public key and then exit normally after LaunchHelper succeeds.
func LaunchHelper(staged string) error {
 target,e:=os.Executable();if e!=nil{return e}
 target,e=filepath.Abs(target);if e!=nil{return e}
 staged,e=filepath.Abs(staged);if e!=nil{return e}
 helper:=filepath.Join(filepath.Dir(staged),"update-helper.exe")
 in,e:=os.Open(target);if e!=nil{return e};defer in.Close()
 out,e:=os.OpenFile(helper,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0700);if e!=nil{return e}
 _,e=io.Copy(out,in);ce:=out.Close()
 if e!=nil{os.Remove(helper);return e};if ce!=nil{os.Remove(helper);return ce}
 cmd:=exec.Command(helper,"--apply-update",target,staged)
 cmd.Dir=filepath.Dir(target)
 if e=cmd.Start();e!=nil{os.Remove(helper);return e}
 return cmd.Process.Release()
}
