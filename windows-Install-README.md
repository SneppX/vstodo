# Install VSTodo on Windows

Download the installer from the [latest VSTodo release](https://github.com/SneppX/vstodo/releases/latest).

## Windows x64

Choose either installer:

- **EXE setup:** `vstodo-setup-<version>-windows-amd64.exe` — interactive setup.
- **MSI:** `vstodo-<version>-windows-amd64.msi` — Windows Installer package.

Both install `vstodo.exe` and `vstodo-installer.exe`, add VSTodo to the system PATH, and provide an uninstall entry.

Open a new terminal after installation:

```powershell
vstodo --version
vstodo-installer version
```

## Windows ARM64

The release pipeline now builds native ARM64 installers:

- **EXE setup:** `vstodo-setup-<version>-windows-arm64.exe` — interactive setup.
- **MSI:** `vstodo-<version>-windows-arm64.msi` — native ARM64 Windows Installer package.

These assets will appear starting with the next release. For older release tags that do not contain them, use the `vstodo_<version>_windows_arm64.zip` portable archive: extract it and add the extracted directory to your user PATH.

## Verify downloads

Every release includes `checksums.txt`. Verify the downloaded asset before running it. Windows installers are currently unsigned, so SmartScreen may display an unknown-publisher warning.
