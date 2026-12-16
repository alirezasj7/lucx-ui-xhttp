#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $EUID == 0 ]] || { echo "Run as root"; exit 1; }
case "$(uname -m)" in
x86_64) arch=amd64; suffix=64
 panel=14adf537a6704486f79325108ba58a1abcb36e610f1be39ef743c1643a61cce2
 core=b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82 ;;
aarch64) arch=arm64; suffix=arm64-v8a
 panel=2d9320665bbd2545e278ed61ae389f3de0fef24253ac21ffe659b65f26736e80
 core=64ed6858982a7f5eb85d88b811089063bd4f17561f4c8f44e0f1dc8e6f6430be ;;
*) echo "Requires Linux amd64 or arm64";exit 1;;
esac
bin=/opt/lucx-xhttp
state=/var/lib/lucx-xhttp
unit=lucx-xhttp.service
if [[ ! -s "$state/state.json" ]]; then
 host=${1:-}
 port=${2:-4430}
 public=${3:-$port}
 [[ -n $host ]] || read -rp "Public IP or DNS name: " host </dev/tty
 [[ $port =~ ^[0-9]{1,5}$ && $public =~ ^[0-9]{1,5}$ && $port != 19857 ]] || exit 1
fi
if ! command -v unzip >/dev/null && ! command -v python3 >/dev/null; then
 apt-get update -qq
 apt-get install -y --no-install-recommends unzip
fi
tmp=$(mktemp -d /var/tmp/lucx.XXXXXXXX)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
fetch(){
 curl -fsSL --retry 3 "$1" -o "$2"
 echo "$3  $2" | sha256sum -c -
}
fetch "https://github.com/alirezasj7/lucx-ui-xhttp/releases/download/v1.0.0/lucx-$arch" panel "$panel"
fetch "https://github.com/XTLS/Xray-core/releases/download/v26.11.9/Xray-linux-$suffix.zip" core.zip "$core"
if command -v unzip >/dev/null; then
 unzip -p core.zip xray >xray
else
 python3 -c 'import shutil,zipfile;shutil.copyfileobj(zipfile.ZipFile("core.zip").open("xray"),open("xray","wb"),65536)'
fi
if ! id lucx-xhttp >/dev/null 2>&1; then
 useradd --system --user-group --home-dir "$state" --shell /usr/sbin/nologin lucx-xhttp
fi
install -d -m755 "$bin"
install -d -m700 -o lucx-xhttp -g lucx-xhttp "$state"
for program in panel xray; do
 install -m755 "$program" "$bin/$program.new"
 mv -f "$bin/$program.new" "$bin/$program"
done
cd "$state"
if [[ ! -e state.json ]]; then
 runuser -u lucx-xhttp -- "$bin/panel" init "$host" "$port" "$public"
fi
cat >"/etc/systemd/system/$unit" <<'UNIT'
[Unit]
Description=LucX XHTTP
After=network.target
[Service]
User=lucx-xhttp
Group=lucx-xhttp
WorkingDirectory=/var/lib/lucx-xhttp
ExecStart=/opt/lucx-xhttp/panel
Restart=on-failure
RestartSec=4
UMask=0077
NoNewPrivileges=yes
PrivateTmp=yes
ProtectHome=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/lucx-xhttp
Environment=GOMAXPROCS=2 GOMEMLIMIT=64MiB
LimitNOFILE=16384
[Install]
WantedBy=multi-user.target
UNIT
chmod 644 "/etc/systemd/system/$unit"
systemctl daemon-reload
systemctl enable "$unit"
systemctl restart "$unit"
for i in {1..15};do
 if curl --noproxy '*' -fsS http://127.0.0.1:19857/ -o /dev/null 2>/dev/null && systemctl is-active --quiet "$unit";then
  echo 'Panel via SSH port forwarding: http://127.0.0.1:19857/'
  echo 'Admin token:'
  "$bin/panel" token
  exit 0
 fi
 sleep 1
done
echo 'Startup failed. Check journalctl -u lucx-xhttp'
exit 1
