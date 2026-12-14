FROM golang:1.25-alpine AS build

ARG MINIO_VERSION=RELEASE.2025-10-15T17-29-55Z
RUN apk add --no-cache git
RUN GOBIN=/out CGO_ENABLED=0 go install github.com/minio/minio@${MINIO_VERSION}

FROM alpine:3.22

RUN apk add --no-cache ca-certificates su-exec && \
    adduser -D -H -u 10001 minio
COPY --from=build /out/minio /usr/local/bin/minio
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

EXPOSE 9000 9001
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
