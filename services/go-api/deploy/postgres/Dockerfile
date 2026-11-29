FROM alpine:3.21@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab AS walg
ARG WALG_VERSION=v3.0.10
ARG WALG_SHA256=d1b720fc1f6f716939fbf29c32b755994dd96a9b374de03cdab607d036bfaea7
RUN set -eu; \
    [ "$(uname -m)" = aarch64 ] || { echo "the pinned WAL-G build is aarch64 only; pin an amd64 checksum before building elsewhere" >&2; exit 1; }; \
    wget -q -O /walg.tar.gz "https://github.com/wal-g/wal-g/releases/download/${WALG_VERSION}/wal-g-pg-22.04-aarch64.tar.gz"; \
    echo "${WALG_SHA256}  /walg.tar.gz" | sha256sum -c -; \
    tar -xzf /walg.tar.gz -C /; \
    mv /wal-g-pg-22.04-aarch64 /wal-g; \
    chmod 0755 /wal-g

FROM postgres:17.6-bookworm@sha256:f3bd19c606e442c3d7bdfa8002e03fe260a1023351e0ea4598032022b68dd6e3
COPY --from=walg /wal-g /usr/local/bin/wal-g
COPY --from=walg /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY postgresql.conf pg_hba.conf /etc/altune-pg/
CMD ["postgres", "-c", "config_file=/etc/altune-pg/postgresql.conf", "-c", "hba_file=/etc/altune-pg/pg_hba.conf"]
