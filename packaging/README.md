# Debian Packaging

This project includes a Debian package layout for `workstation-agent`.

## Package contents

- `/usr/bin/workstation-agent`
- `/etc/workstation-agent/config.yaml`
- `/usr/lib/systemd/system/workstation-agent.service`
- `/usr/share/doc/workstation-agent/README.md`

The package also installs maintainer scripts that:

- create `/var/lib/workstation-agent`;
- create `/var/lib/workstation-agent/playbooks`;
- reload `systemd`;
- enable `workstation-agent.service` on install.

The service is not force-started on first install because the default config
contains placeholder values and usually needs to be edited first.

## Build on Debian/Ubuntu

```bash
chmod +x packaging/build-deb.sh
./packaging/build-deb.sh 0.1.0 amd64
```

Output:

```text
dist/workstation-agent_0.1.0_amd64.deb
```

## Build from Windows

Use the PowerShell helper to prepare the package root and cross-compile the
Linux binary:

```powershell
powershell.exe -ExecutionPolicy Bypass -File .\packaging\build-deb.ps1
```

If `dpkg-deb` is available in the environment, the script will also produce the
final `.deb`. Otherwise it leaves a ready-to-pack staging directory under
`dist/pkgroot/`.
