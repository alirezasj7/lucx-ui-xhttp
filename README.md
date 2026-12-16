# LucX XHTTP

A single-profile fork of [LucX-UI](https://github.com/AlexeyLCP/lucx-ui), based on [3x-ui](https://github.com/MHSanaei/3x-ui). Fresh installations only. Existing LucX and 3x-ui databases are not imported. The management server, storage and interface have been rewritten for low-memory Linux systems. The Xray configuration types were adapted from the upstream project.

## Install

Debian 13 with systemd, curl, a free TCP port and approximately 200 MiB free disk space. Linux amd64 and arm64 binaries are prebuilt. Run as root. Replace the documentation address and ports below with your own.

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/alirezasj7/lucx-ui-xhttp/main/install.sh) 203.0.113.10 6374 6374
```

Arguments are the public IP or DNS name, internal TCP port (1024–65535 except 19857) and public TCP port (1–65535). For NAT mapping 8443 → 6374 use 6374 8443. Only the tunnel and SSH need forwarded ports. The installer verifies the panel and Xray downloads, creates a dedicated user and prints an admin token. Running it again preserves existing keys, ports and users. Save the token privately.

## Open the dashboard

On your computer, replace the SSH user, address and port and keep the terminal open.

```bash
ssh -N -L 19857:127.0.0.1:19857 root@203.0.113.10 -p 22
```

Open http://127.0.0.1:19857/ and enter the token. To retrieve it as root run `cd /var/lib/lucx-xhttp && /opt/lucx-xhttp/panel token`. Management is loopback-only. Do not expose this HTTP endpoint to the internet.

One enabled user is created on first install. Add, disable or delete accounts and export a VLESS link or a full Xray JSON file. Changes restart the core and briefly interrupt existing sessions. Account credentials are permanent until disabled or deleted. No quotas, traffic history, subscriptions, database engine or extra networking services.

## Fixed profile

Xray-core v26.11.9, VLESS, XHTTP packet-up, xtls-rprx-vision, ML-KEM-768 VLESS Encryption with native 0-RTT and no additional TLS layer. Each server generates its own key pair and path. Each user gets a separate UUID. The client sends up to 24576 bytes per upload request with a 10 ms minimum interval. XMUX maxConcurrency, cMaxReuseTimes and hMaxRequestTimes are all 1. This can create many TCP connections.

Use the JSON export if an importer drops the XHTTP extra fields. Run `xray run -c profile.json` with a compatible Xray client. SOCKS5 listens locally on 29857 and HTTP on 29859. Keep exports private.

## Operations

- Check service and memory with `systemctl status lucx-xhttp` and `systemctl show lucx-xhttp -p MemoryCurrent -p MemoryPeak`.
- Back up /var/lib/lucx-xhttp/state.json privately before upgrades. It contains credentials and the server key. core.json is regenerated.
- The systemd service sets GOMEMLIMIT=64MiB per Go process as a soft target. Sustained memory use depends on traffic and concurrent connections.
- Stop with `systemctl disable --now lucx-xhttp`. Remove the unit and /opt/lucx-xhttp to uninstall. Preserve /var/lib/lucx-xhttp for recovery.

## Build and test

Go 1.24 or newer. No Node or external Go modules. Set XRAY_BIN to the absolute path of Xray v26.11.9 to run real configuration, startup and account lifecycle tests.

```bash
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o lucx-amd64 .
```

The installer downloads [Xray-core](https://github.com/XTLS/Xray-core/releases/tag/v26.11.9) separately. It uses only one inbound type. The standard Xray executable still contains its other built-in capabilities.

## License

GPL-3.0. See LICENSE. Historical LucX components and their license split are documented in docs/LICENSING.md. The PolyForm-specific modules are absent from this edition.
