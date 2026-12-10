# Native update architecture

Status: design, not implemented.

The Windows x64 application checks https://api.github.com/repos/Kurama1-maker/GTA-Mod-Hub-Ultimate/releases/latest for stable releases. Compare numeric semantic versions, not strings. Never downgrade automatically.

Release assets: GTA-Mod-Hub-Ultimate.exe, manifest.json, manifest.sig. The manifest contains version, asset name, size and SHA-256. Verify an Ed25519 signature with a public key embedded in the application before accepting the manifest; verify downloaded bytes against the signed manifest. Keep the private key outside the repository. HTTPS alone is not the signature check.

Download into a temporary file beside the executable. Launch a native helper, wait for the running application to exit, rename the old executable to a backup, replace it and restart. Restore backup if replacement fails. Keep settings and mod backups separate from application files. Never modify GTA archives during an app update.

Release gate: Windows build, signature verification tests, interrupted download test, rollback test, and Windows smoke test. Do not publish a production release until these pass.
