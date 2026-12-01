FROM mariadb:11.8

# Define environment variables to avoid interactions during installation
ENV DEBIAN_FRONTEND=noninteractive \
  TERM=xterm

# 🛠️ Installation of system utilities, SSH, and Supervisor
# Remove package-generated SSH host keys in the same layer so unique keys are created at runtime
RUN apt-get update && \
  apt-get install -y --no-install-recommends \
  openssh-server \
  openssl \
  supervisor \
  rsync \
  vim \
  nano \
  htop \
  iotop \
  net-tools \
  percona-toolkit \
  sysbench \
  pigz \
  wget \
  screen \
  curl \
  git \
  unzip \
  ca-certificates && \
  mkdir -p /var/run/sshd /var/log/supervisor /exemples /datas && \
  rm -f /etc/ssh/ssh_host_*_key /etc/ssh/ssh_host_*_key.pub && \
  # Cleaning up apt caches to reduce image size
  apt-get clean && \
  rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/*

# 🔐 SSH Configuration
# Note: Credentials and keys are NOT baked into the image.
RUN sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin yes/' /etc/ssh/sshd_config && \
  sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config

# ⚙️ Configuration
# Copying the MariaDB conditional startup script
COPY --chmod=0755 scripts/start_mariadb.sh /usr/local/bin/start_mariadb.sh

# Copying Supervisor configuration
COPY conf/supervisord.conf /etc/supervisor/conf.d/supervisord.conf

# Exposed ports
EXPOSE 22 3306

# Volumes and Working Directory
VOLUME ["/datas"]
WORKDIR /datas

# 🔐 SSH Key Directory Setup
# Host keys are generated at runtime in start_mariadb.sh (never baked into the image).
# Public keys should be mounted at runtime (e.g. -v ./id_rsa.pub:/root/.ssh/authorized_keys:ro).
RUN mkdir -p /root/.ssh && \
  chmod 700 /root/.ssh

LABEL org.opencontainers.image.title="Multi-DB Docker Environment" \
  org.opencontainers.image.description="MariaDB 11.8 laboratory image with SSH, Supervisor, sysbench, and Percona Toolkit for Galera and Replication topologies" \
  org.opencontainers.image.url="https://hub.docker.com/r/jmrenouard/multi-db-docker-env" \
  org.opencontainers.image.source="https://github.com/jmrenouard/multi-db-docker-env" \
  org.opencontainers.image.documentation="https://multi-db-docker-env.lightpath.fr/" \
  org.opencontainers.image.licenses="GPL-3.0-only"

HEALTHCHECK --interval=30s --timeout=5s --start-period=45s --retries=3 \
  CMD ["bash", "-c", "MYSQL_PWD=\"${MARIADB_ROOT_PASSWORD:-}\" mariadb-admin ping -h 127.0.0.1 -u root --silent"]

# Startup via Supervisor which manages SSH and MariaDB
CMD ["/usr/bin/supervisord", "-c", "/etc/supervisor/conf.d/supervisord.conf"]
