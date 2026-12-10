//go:build windows

package updater

import (
 "context"
 "crypto/ed25519"
 "fmt"
 "os"
 "path/filepath"
)

type Controller struct {
 Current string
 PublicKey ed25519.PublicKey
}

func (c Controller) Check(ctx context.Context)(*Release,error){
 return Latest(ctx,c.Current)
}

func (c Controller) Install(ctx context.Context,r *Release)error{
 if len(c.PublicKey)!=ed25519.PublicKeySize{return fmt.Errorf("update signing key not configured")}
 exe,e:=os.Executable();if e!=nil{return e}
 if filepath.Base(exe)!="GTA-Mod-Hub-Ultimate.exe"{return fmt.Errorf("unexpected executable name")}
 staged,e:=Stage(ctx,r,c.Current,filepath.Dir(exe),c.PublicKey);if e!=nil{return e}
 if e=LaunchHelper(staged);e!=nil{os.RemoveAll(filepath.Dir(staged));return e}
 return nil // UI must now close normally.
}

func (c Controller) Dispatch(args []string)(bool,error){
 if len(args)==0||args[0]!="--apply-update"{return false,nil}
 if len(args)!=3{return true,fmt.Errorf("invalid helper arguments")}
 if len(c.PublicKey)!=ed25519.PublicKeySize{return true,fmt.Errorf("update signing key not configured")}
 return true,Replace(args[1],args[2],c.Current,c.PublicKey)
}
