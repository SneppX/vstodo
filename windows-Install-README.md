# Install VSTodo on Windows

Download the installer from the [latest VSTodo release](https://github.com/SneppX/vstodo/releases/latest).

## Windows x64

Choose either installer:

- **EXE setup:** `vstodo-setup-<version>-windows-amd64.exe` — interactive setup.
- **MSI:** `vstodo-<version>-windows-amd64.msi` — Windows Installer package.

Both are per-machine installers: they require administrator approval, install to Program Files, add VSTodo to the system PATH, and provide an uninstall entry. They are not Authenticode-signed yet, so Windows SmartScreen may show an unknown-publisher warning. New releases also include Sigstore build provenance, which is a separate verification layer.

Open a new terminal after installation:

```powershell
vstodo --version
vstodo-installer version
```

## Windows ARM64

The release pipeline now builds native ARM64 installers:

- **EXE setup:** `vstodo-setup-<version>-windows-arm64.exe` — interactive setup.
- **MSI:** `vstodo-<version>-windows-arm64.msi` — native ARM64 Windows Installer package.

Native ARM64 EXE and MSI installers are included in current releases. Older tags may not contain them; use the `vstodo_<version>_windows_arm64.zip` portable archive when necessary.

## User-scoped installation without administrator rights

The EXE and MSI installers are per-machine and require elevation. For a user-scoped installation, download and extract the matching portable ZIP, open PowerShell in the extracted directory, and run:

```powershell
.\\vstodo-installer.exe install --source .\\vstodo.exe
vstodo --version
```

The native installer installs under the current user profile and updates the user PATH. Open a new terminal after installation.

## Verify downloads

New releases include `attestation.sigstore.json`. Verify the signed checksum manifest and the exact installer before running it:

```powershell
gh attestation verify .\\checksums.txt -R SneppX/vstodo --bundle .\\attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
gh attestation verify .\\vstodo-setup-<version>-windows-amd64.exe -R SneppX/vstodo --bundle .\\attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
Get-FileHash .\\vstodo-setup-<version>-windows-amd64.exe -Algorithm SHA256
```

Older releases may not have a provenance bundle. Sigstore provenance does not replace Authenticode signing.
