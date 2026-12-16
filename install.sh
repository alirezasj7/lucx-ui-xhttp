#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $EUID == 0 && $(uname -m) == x86_64 ]] || { echo 'Requires root on Debian amd64'; exit 1; }
host=${1:?Pass public IPv4 address and optional HTTPS port}
port=${2:-6374}
[[ $host =~ ^[0-9.]+$ && $port =~ ^[1-9][0-9]{3,4}$ ]] && ((port>=1024 && port<=65535)) || exit 1
for path in /usr/local/x-ui /etc/x-ui /opt/lucx-xhttp /etc/systemd/system/x-ui.service /etc/haproxy; do
 [[ ! -e $path ]] || { echo "Existing installation: $path. Refusing to overwrite."; exit 1; }
done
apt-get update -qq
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends curl unzip openssl python3 haproxy iproute2 ca-certificates
python3 -c 'import ipaddress,sys;ipaddress.IPv4Address(sys.argv[1])' "$host"
for p in "$port" 19858 19859 62789 11111; do
 [[ -z $(ss -Hlt "sport = :$p") ]] || { echo "Port $p busy"; exit 1; }
done
[[ $port != 19858 && $port != 19859 && $port != 11111 && $port != 62789 ]] || exit 1
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
curl -fsSL --retry 3 https://github.com/alirezasj7/lucx-ui-xhttp/releases/download/v2.1.1/x-ui -o x-ui
echo 'e9bc70744dacb49c0b2dd5dbea4f6ea60a402dcb2520755bdef10ea8924a2495  x-ui'|sha256sum -c -
curl -fsSL --retry 3 https://github.com/XTLS/Xray-core/releases/download/v26.11.9/Xray-linux-64.zip -o core.zip
echo 'b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82  core.zip'|sha256sum -c -
unzip -q core.zip xray geoip.dat
useradd -r -d /etc/x-ui -s /usr/sbin/nologin lucxpanel
mkdir -p /usr/local/x-ui/bin /etc/x-ui
chmod 755 /usr/local/x-ui
install -m755 x-ui /usr/local/x-ui/
install -m755 xray /usr/local/x-ui/bin/xray-linux-amd64
install -m644 geoip.dat /usr/local/x-ui/bin/
cd /usr/local/x-ui
pw=$(openssl rand -hex 16)
./x-ui setting -username lucxadmin -password "$pw" -port 19858 -listenIP 127.0.0.1 -webBasePath / >"$tmp/setup" 2>&1
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 365 -keyout "$tmp/key" -out "$tmp/cert" -subj "/CN=$host" -addext "subjectAltName=IP:$host"
cat "$tmp/cert" "$tmp/key" >/etc/haproxy/lucx.pem
python3 - "$host" "$port" <<'PY'
import sys,sqlite3,secrets
host,port=sys.argv[1:]
a,b=['/'+secrets.token_hex(12)+'/' for _ in range(2)]
with sqlite3.connect('/etc/x-ui/x-ui.db') as db:
 for k,v in dict(subListen='127.0.0.1',subPort='19859',subJsonEnable='true',subPath=a,subJsonPath=b,subURI=f'https://{host}:{port}{a}',subJsonURI=f'https://{host}:{port}{b}').items():
  db.execute('delete from settings where key=?',(k,))
  db.execute('insert into settings(key,value) values(?,?)',(k,v))
open('/etc/haproxy/haproxy.cfg','w').write(f"""global
  user haproxy
  group haproxy
  maxconn 128
  nbthread 1
defaults
  mode http
  timeout connect 5s
  timeout client 65s
  timeout server 65s
  timeout tunnel 1h
  timeout http-request 12s
frontend lucx
  bind :{port} ssl crt /etc/haproxy/lucx.pem ssl-min-ver TLSv1.2
  http-request set-header X-Forwarded-Proto https
  http-request set-header X-Forwarded-For %[src]
  http-request set-header X-Real-IP %[src]
  use_backend subs if {{ path_beg {a} {b} }}
  default_backend panel
backend panel
  server localpanel 127.0.0.1:19858
backend subs
  server localsub 127.0.0.1:19859
""")
PY
chown -R lucxpanel:lucxpanel /etc/x-ui bin
cat >/etc/systemd/system/x-ui.service <<'UNIT'
[Unit]
Description=LucX UI XHTTP
After=network.target
[Service]
User=lucxpanel
WorkingDirectory=/usr/local/x-ui
Environment=GOMEMLIMIT=64MiB GOMAXPROCS=2 GOGC=60 XUI_LOG_FOLDER=/var/log/lucx HOME=/etc/x-ui
LogsDirectory=lucx
ExecStart=/usr/local/x-ui/x-ui
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true
[Install]
WantedBy=multi-user.target
UNIT
chmod 644 /etc/systemd/system/x-ui.service
haproxy -c -f /etc/haproxy/haproxy.cfg
systemctl daemon-reload
systemctl enable --now x-ui
systemctl enable haproxy
systemctl restart haproxy
curl -kfSs --retry 8 --retry-connrefused --retry-delay 1 "https://127.0.0.1:$port/csrf-token" >/dev/null
openssl x509 -in "$tmp/cert" -noout -fingerprint -sha256
printf 'https://%s:%s/\nUsername: lucxadmin\nPassword: %s\n' "$host" "$port" "$pw"
