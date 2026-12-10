package updater

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
)

type Manifest struct {
 Version string `json:"version"`
 Asset string `json:"asset"`
 Size int64 `json:"size"`
 SHA256 string `json:"sha256"`
}

func VerifyManifest(data, signature []byte, key ed25519.PublicKey) (Manifest, error) {
 var m Manifest
 if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key,data,signature) { return m,errors.New("invalid update signature") }
 if err:=json.Unmarshal(data,&m); err!=nil { return m,err }
 digest,err:=hex.DecodeString(m.SHA256)
 if err!=nil || len(digest)!=sha256.Size || m.Size<=0 || m.Size>500*1024*1024 || m.Asset!="GTA-Mod-Hub-Ultimate.exe" || m.Version=="" { return m,errors.New("invalid manifest") }
 return m,nil
}

func VerifyAsset(r io.Reader,m Manifest) error {
 if m.Size<=0 || m.Size>500*1024*1024 { return errors.New("invalid size") }
 h:=sha256.New()
 n,err:=io.Copy(h,io.LimitReader(r,m.Size+1))
 if err!=nil { return err }
 if n!=m.Size || hex.EncodeToString(h.Sum(nil))!=m.SHA256 { return errors.New("update asset integrity check failed") }
 return nil
}
