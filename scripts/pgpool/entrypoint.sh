#!/bin/bash
set -euo pipefail
if [ -d /tmp/ssl-src ]; then
    mkdir -p /var/lib/pgpool/ssl
    cp /tmp/ssl-src/ca-cert.pem /tmp/ssl-src/server.crt /tmp/ssl-src/server.key /var/lib/pgpool/ssl/
    chown -R postgres:postgres /var/lib/pgpool/ssl
    chmod 644 /var/lib/pgpool/ssl/*.crt /var/lib/pgpool/ssl/*.pem 2>/dev/null || true
    chmod 600 /var/lib/pgpool/ssl/*.key /var/lib/pgpool/ssl/*-key.pem 2>/dev/null || true
fi
CONF="/etc/pgpool2/pgpool.conf"
cp /etc/pgpool2/pgpool.conf.orig "$CONF"
cp /etc/pgpool2/pcp.conf.orig /etc/pgpool2/pcp.conf
while IFS= read -r -d '' e; do
    k="${e%%=*}"; v="${e#*=}"
    [[ "$k" == PGPOOL_PARAMS_* ]] || continue
    k="${k#PGPOOL_PARAMS_}"; k="${k,,}"
    if [[ "$v" =~ ^([0-9]+|on|off|true|false)$ ]]; then
        printf '%s = %s\n' "$k" "$v" >> "$CONF"
    else
        printf "%s = '%s'\n" "$k" "${v//\'/\'\'}" >> "$CONF"
    fi
done < <(env -0)
[ -n "${PGPOOL_PCP_USER:-}" ] && [ -n "${PGPOOL_PCP_PASSWORD:-}" ] && printf '%s:%s\n' "$PGPOOL_PCP_USER" "$(pg_md5 "$PGPOOL_PCP_PASSWORD")" >> /etc/pgpool2/pcp.conf
chown postgres:postgres "$CONF" /etc/pgpool2/pool_hba.conf /etc/pgpool2/pcp.conf
exec gosu postgres pgpool -n -f "$CONF" -F /etc/pgpool2/pcp.conf -a /etc/pgpool2/pool_hba.conf
