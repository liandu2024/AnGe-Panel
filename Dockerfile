# AnGe-Panel Official Prebuilt Release Container Image (Sourceless Distribution)
FROM alpine:3.21

ARG TARGETARCH
ARG ANGE_REPO=liandu2024/AnGe-Panel
ARG ANGE_VERSION=latest

WORKDIR /app

ENV ANGE_RUNTIME_ENV=docker

COPY ./docker/entrypoint.sh /entrypoint.sh

EXPOSE 3005

RUN set -eu; \
    apk add --no-cache bash ca-certificates curl su-exec tar tzdata; \
    case "${TARGETARCH}" in \
      amd64|arm64|386|riscv64) BIN_ARCH="${TARGETARCH}" ;; \
      arm) BIN_ARCH="armv7" ;; \
      *) echo "Unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    VERSION="${ANGE_VERSION#v}"; \
    if [ "${VERSION}" = "latest" ] || [ -z "${VERSION}" ]; then \
      TAG="$(curl -fsSL "https://api.github.com/repos/${ANGE_REPO}/releases/latest" | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"; \
      [ -n "${TAG}" ] || { echo "Failed to resolve latest release tag" >&2; exit 1; }; \
      VERSION="${TAG#v}"; \
    else \
      TAG="v${VERSION}"; \
    fi; \
    BASE_URL="https://github.com/${ANGE_REPO}/releases/download/${TAG}"; \
    TARBALL="ange-panel_${VERSION}_linux_${BIN_ARCH}.tar.gz"; \
    curl -fsSL "${BASE_URL}/${TARBALL}" -o "/tmp/${TARBALL}"; \
    curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o /tmp/SHA256SUMS.txt; \
    EXPECTED_SHA="$(awk -v f="${TARBALL}" '$2 == f || $2 == ("*" f) { print $1; exit }' /tmp/SHA256SUMS.txt)"; \
    [ -n "${EXPECTED_SHA}" ] || { echo "Missing SHA256 entry for ${TARBALL} in SHA256SUMS.txt" >&2; exit 1; }; \
    echo "${EXPECTED_SHA}  /tmp/${TARBALL}" | sha256sum -c -; \
    tar -xzf "/tmp/${TARBALL}" -C /tmp ange-panel; \
    mv /tmp/ange-panel /app/ange-panel; \
    chmod 0755 /app/ange-panel /entrypoint.sh; \
    curl -fsSL "${BASE_URL}/ange-panel-seed.tar.gz" -o /tmp/ange-panel-seed.tar.gz; \
    EXPECTED_SEED_SHA="$(awk '$2 == "ange-panel-seed.tar.gz" || $2 == "*ange-panel-seed.tar.gz" { print $1; exit }' /tmp/SHA256SUMS.txt)"; \
    [ -n "${EXPECTED_SEED_SHA}" ] || { echo "Missing SHA256 entry for ange-panel-seed.tar.gz in SHA256SUMS.txt" >&2; exit 1; }; \
    echo "${EXPECTED_SEED_SHA}  /tmp/ange-panel-seed.tar.gz" | sha256sum -c -; \
    mkdir -p /app/seed; \
    tar -xzf /tmp/ange-panel-seed.tar.gz -C /app/seed; \
    rm -f "/tmp/${TARBALL}" /tmp/SHA256SUMS.txt /tmp/ange-panel-seed.tar.gz; \
    /app/ange-panel -config; \
    mkdir -p /app/defaults; \
    rm -rf /app/defaults/conf; \
    mv /app/conf /app/defaults/conf

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/ange-panel"]
