//go:build windows

package updater

import (
 "context"
 "fmt"
 "syscall"
 "unsafe"
)

var messageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func dialog(owner uintptr, message string, flags uintptr) uintptr {
 title,_:=syscall.UTF16PtrFromString("GTA Mod Hub Ultimate")
 body,e:=syscall.UTF16PtrFromString(message);if e!=nil{return 0}
 result,_,_:=messageBox.Call(owner,uintptr(unsafe.Pointer(body)),uintptr(unsafe.Pointer(title)),flags)
 return result
}

// ShowUpdateDialog is intended for a dedicated update worker. The UI must
// prevent concurrent update operations and close normally if restart is true.
func (c Controller) ShowUpdateDialog(ctx context.Context,owner uintptr,manual bool)(restart bool){
 r,e:=c.Check(ctx)
 if e!=nil{if manual{dialog(owner,"Updatesuche fehlgeschlagen: "+e.Error(),0x10)};return false}
 if r==nil{if manual{dialog(owner,"Installierte Version: "+c.Current+"\nKeine neuere Version verfügbar.",0x40)};return false}
 if len(c.PublicKey)!=32{if manual{dialog(owner,"Update-Signaturschlüssel fehlt. Installation gesperrt.",0x10)};return false}
 msg:=fmt.Sprintf("Installiert: %s\nVerfügbar: %s\n\nUpdate herunterladen und installieren?",c.Current,r.Tag)
 if dialog(owner,msg,0x24|0x100)!=6{return false}
 if e=c.Install(ctx,r);e!=nil{dialog(owner,"Update fehlgeschlagen: "+e.Error(),0x10);return false}
 return true
}
