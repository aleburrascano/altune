#!/bin/sh
set -eu
cd /tls
if [ -s server.key ] && [ -s server.crt ] && [ -s ssl.conf ] && openssl x509 -checkend "$((RENEW_DAYS * 86400))" -noout -in server.crt >/dev/null; then
    echo kept
    exit 0
fi
state=created
[ ! -s server.crt ] || state=renewed
umask 077
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days "$VALID_DAYS" \
    -keyout server.key.new -out server.crt.new -subj /CN=altune-pg \
    -addext "subjectAltName=DNS:altune-pg,IP:$PG_HOST" 2>/dev/null
cat >ssl.conf.new <<'CONF'
ssl = on
ssl_cert_file = '/etc/altune-pg/tls/server.crt'
ssl_key_file = '/etc/altune-pg/tls/server.key'
CONF
chown postgres:postgres server.key.new server.crt.new ssl.conf.new
chmod 600 server.key.new
chmod 644 server.crt.new ssl.conf.new
mv server.key.new server.key
mv server.crt.new server.crt
mv ssl.conf.new ssl.conf
echo "$state"
