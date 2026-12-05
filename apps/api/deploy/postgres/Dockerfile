FROM alpine:3.21@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab AS walg
ARG WALG_VERSION=v3.0.10
ARG WALG_SHA256_AARCH64=d1b720fc1f6f716939fbf29c32b755994dd96a9b374de03cdab607d036bfaea7
ARG WALG_SHA256_AMD64=5dac31ca337fda10a0e22cf722ee751cd64d4b972fb99fe3cedac1f73f5a2fa4
RUN set -eu; \
    case "$(uname -m)" in \
        aarch64) arch=aarch64; sum=$WALG_SHA256_AARCH64 ;; \
        x86_64) arch=amd64; sum=$WALG_SHA256_AMD64 ;; \
        *) echo "no pinned WAL-G build for $(uname -m)" >&2; exit 1 ;; \
    esac; \
    wget -q -O /walg.tar.gz "https://github.com/wal-g/wal-g/releases/download/${WALG_VERSION}/wal-g-pg-22.04-${arch}.tar.gz"; \
    echo "${sum}  /walg.tar.gz" | sha256sum -c -; \
    tar -xzf /walg.tar.gz -C /; \
    mv "/wal-g-pg-22.04-${arch}" /wal-g; \
    chmod 0755 /wal-g

FROM postgres:17.6-bookworm@sha256:f3bd19c606e442c3d7bdfa8002e03fe260a1023351e0ea4598032022b68dd6e3
COPY --from=walg /wal-g /usr/local/bin/wal-g
COPY --from=walg /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY postgresql.conf pg_hba.conf /etc/altune-pg/
CMD ["postgres", "-c", "config_file=/etc/altune-pg/postgresql.conf", "-c", "hba_file=/etc/altune-pg/pg_hba.conf"]
