FROM debian:trixie-slim
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates gosu postgresql-common && \
    install -d -m 0755 /etc/apt/keyrings && \
    curl -fsSL -o /etc/apt/keyrings/pgdg.asc https://www.postgresql.org/media/keys/ACCC4CF8.asc && \
    echo "deb [signed-by=/etc/apt/keyrings/pgdg.asc] https://apt.postgresql.org/pub/repos/apt trixie-pgdg main" > /etc/apt/sources.list.d/pgdg.list && \
    apt-get update && apt-get install -y --no-install-recommends pgpool2 postgresql-client-19 && \
    rm -rf /var/lib/apt/lists/* && cp /etc/pgpool2/pgpool.conf /etc/pgpool2/pgpool.conf.orig && \
    cp /etc/pgpool2/pcp.conf /etc/pgpool2/pcp.conf.orig && \
    mkdir -p /var/lib/pgpool/ssl /var/run/postgresql /var/log/postgresql && \
    chown -R postgres:postgres /etc/pgpool2 /var/lib/pgpool /var/run/postgresql /var/log/postgresql
COPY entrypoint.sh /usr/local/bin/pgpool-entrypoint.sh
RUN chmod 755 /usr/local/bin/pgpool-entrypoint.sh
EXPOSE 9999 9898
ENTRYPOINT ["/usr/local/bin/pgpool-entrypoint.sh"]
