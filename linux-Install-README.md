# Install VSTodo on Linux

Download native packages or standalone archives from the [latest VSTodo release](https://github.com/SneppX/vstodo/releases/latest).

## Debian and Ubuntu

Download the matching `.deb` package, then run:

```sh
sudo apt install ./vstodo_*_linux_*.deb
vstodo --version
```

Use the `arm64` package on supported ARM64 systems.

## Fedora, RHEL and compatible distributions

```sh
sudo dnf install ./vstodo_*_linux_*.rpm
vstodo --version
```

## Alpine Linux

```sh
sudo apk add --allow-untrusted ./vstodo_*_linux_*.apk
vstodo --version
```

## Arch Linux

Install the generated Arch package with:

```sh
sudo pacman -U ./vstodo_*_linux_*.pkg.tar.zst
vstodo --version
```

## Portable installation

Download the matching Linux `.tar.gz` archive, extract it, and place the binary on your PATH:

```sh
tar -xzf vstodo_*_linux_*.tar.gz
sudo install -m 0755 vstodo /usr/local/bin/vstodo
sudo install -m 0755 vstodo-installer /usr/local/bin/vstodo-installer
vstodo --version
```

## Package verification

New releases include the Sigstore-signed `attestation.sigstore.json` bundle. Verify the checksum manifest and the package you downloaded before installation:

```sh
gh attestation verify ./checksums.txt -R SneppX/vstodo --bundle ./attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
gh attestation verify ./vstodo_<version>_linux_amd64.deb -R SneppX/vstodo --bundle ./attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
sha256sum --check --ignore-missing checksums.txt
```

Replace the example filename with the exact DEB, RPM, APK, Arch, or TAR.GZ asset you downloaded. Older releases may not include signed provenance. Linux packages are not yet signed with distribution-specific GPG or APK repository keys.
