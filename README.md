# LucX UI · Frankfurt XHTTP edition

Fork of [AlexeyLCP/lucx-ui](https://github.com/AlexeyLCP/lucx-ui) at 3dbff05. This edition keeps the LucX dashboard, accounts, traffic counters, quotas, expiry, QR codes, subscriptions and Xray routing. New inbounds use VLESS XHTTP packet-up, native ML-KEM and Vision. Only Xray is installed as a proxy core. Shared upstream code still includes other protocol types.

## Single-server edition 2.1.1

The menu retains the dashboard, inbounds, clients, groups, outbounds, routing and panel settings. The separate Nodes, Hosts, Sponsors, API Docs, Scanner Guard, Clean IP, plugins and tunnel pages are omitted. Read access for node and host lists remains available to local inbound and QR forms. The build skips the remote heartbeat, remote traffic sync, scanner refresh and unused sidecar jobs. The shared Xray editor is still available to routing and outbound controls.

Use this edition for local XHTTP only. Do not replace a multi-node installation or an installation relying on scanner rules or sidecar services with this build.

## Fresh Debian 13 amd64 server

Replace 192.0.2.1 with the public IPv4 address. Run as root on a clean system with systemd.

```bash
curl -fsSL https://raw.githubusercontent.com/alirezasj7/lucx-ui-xhttp/main/install.sh -o /root/lucx-install.sh && bash /root/lucx-install.sh 192.0.2.1 6374
```

Forward TCP 6374 for HTTPS and a separate TCP port for the inbound. Use the same internal and external port. Save the printed password and verify the self-signed certificate fingerprint. Clients that require a trusted certificate need a valid certificate in /etc/haproxy/lucx.pem. Renew it before one year. Create a VLESS inbound in the web panel, choose the forwarded port and add a client. Use the client QR or URL. HAProxy routes the generated subscription paths and the panel on the same HTTPS port. If you change the internal panel ports or subscription paths, update HAProxy and the public subscription URLs together.

The installer downloads the prebuilt panel and Xray 26.11.9. It refuses existing installations. Version 1 has a different database format. Do not use upstream installers, updater scripts or the upstream self-update button on this fork. Back up /etc/x-ui, /usr/local/x-ui and /etc/haproxy before changing versions. The 64 MiB Go memory target is not a hard limit. A 256 MiB host has not been validated under load.

See [licensing](docs/LICENSING.md) and the original copyright and license files. This fork is independent of the upstream maintainers.
