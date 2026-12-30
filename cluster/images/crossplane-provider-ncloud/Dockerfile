FROM alpine:3.24.2 AS terraform
ARG TARGETOS
ARG TARGETARCH
ARG TERRAFORM_VERSION
ARG TERRAFORM_PROVIDER_SOURCE
ARG TERRAFORM_PROVIDER_VERSION
ARG TERRAFORM_PROVIDER_DOWNLOAD_NAME
ARG TERRAFORM_PROVIDER_DOWNLOAD_URL_PREFIX
ARG TERRAFORM_PROVIDER_SHA256_linux_amd64
ARG TERRAFORM_PROVIDER_SHA256_linux_arm64
ARG TERRAFORM_OFFICIAL_VERSION
ARG TERRAFORM_OFFICIAL_DOWNLOAD_URL_PREFIX
ARG TERRAFORM_OFFICIAL_SHA256_linux_amd64
ARG TERRAFORM_OFFICIAL_SHA256_linux_arm64

ADD https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_${TARGETOS}_${TARGETARCH}.zip /tmp/terraform.zip
ADD ${TERRAFORM_PROVIDER_DOWNLOAD_URL_PREFIX}/${TERRAFORM_PROVIDER_DOWNLOAD_NAME}_${TERRAFORM_PROVIDER_VERSION}_${TARGETOS}_${TARGETARCH}.zip /tmp/base.zip
ADD ${TERRAFORM_OFFICIAL_DOWNLOAD_URL_PREFIX}/${TERRAFORM_PROVIDER_DOWNLOAD_NAME}_${TERRAFORM_OFFICIAL_VERSION}_${TARGETOS}_${TARGETARCH}.zip /tmp/official.zip

# Keep both versions under the same normalized source address. Terraform selects
# the exact requirement written by Upjet for each resource workspace.
RUN set -eu; \
    platform="${TARGETOS}_${TARGETARCH}"; \
    case "$platform" in \
      linux_amd64) base="$TERRAFORM_PROVIDER_SHA256_linux_amd64"; official="$TERRAFORM_OFFICIAL_SHA256_linux_amd64" ;; \
      linux_arm64) base="$TERRAFORM_PROVIDER_SHA256_linux_arm64"; official="$TERRAFORM_OFFICIAL_SHA256_linux_arm64" ;; \
      *) echo "no pinned provider digests for $platform" >&2; exit 1 ;; \
    esac; \
    test -n "$base"; test -n "$official"; \
    printf '%s  /tmp/base.zip\n%s  /tmp/official.zip\n' "$base" "$official" | sha256sum -c -; \
    unzip /tmp/terraform.zip terraform -d /usr/local/bin; \
    chmod +x /usr/local/bin/terraform; \
    source_path=$(echo "$TERRAFORM_PROVIDER_SOURCE" | tr '[:upper:]' '[:lower:]'); \
    for archive in base official; do \
      version="$TERRAFORM_PROVIDER_VERSION"; \
      if [ "$archive" = official ]; then version="$TERRAFORM_OFFICIAL_VERSION"; fi; \
      dir="/terraform/provider-mirror/registry.terraform.io/$source_path/$version/$platform"; \
      binary="${TERRAFORM_PROVIDER_DOWNLOAD_NAME}_v${version}"; \
      mkdir -p "$dir"; \
      unzip "/tmp/$archive.zip" "$binary" -d "$dir"; \
      chmod +x "$dir/$binary"; \
    done

FROM alpine:3.24.2
RUN apk --no-cache add ca-certificates bash
ARG TARGETOS
ARG TARGETARCH
ARG TERRAFORM_VERSION
ARG TERRAFORM_PROVIDER_SOURCE
ARG TERRAFORM_PROVIDER_VERSION
ARG TERRAFORM_OFFICIAL_VERSION

COPY --from=terraform /usr/local/bin/terraform /usr/local/bin/terraform
COPY --from=terraform /terraform /terraform
COPY terraformrc.hcl /terraform/.terraformrc
COPY bin/${TARGETOS}_${TARGETARCH}/provider /usr/local/bin/provider

ENV TF_CLI_CONFIG_FILE=/terraform/.terraformrc
ENV TF_FORK=0
ENV TERRAFORM_VERSION=${TERRAFORM_VERSION}
ENV TERRAFORM_PROVIDER_SOURCE=${TERRAFORM_PROVIDER_SOURCE}
ENV TERRAFORM_PROVIDER_VERSION=${TERRAFORM_PROVIDER_VERSION}
ENV TERRAFORM_OFFICIAL_VERSION=${TERRAFORM_OFFICIAL_VERSION}

USER 65532
EXPOSE 8080
ENTRYPOINT ["provider"]
