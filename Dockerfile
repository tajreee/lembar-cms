FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS panel
WORKDIR /panel
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS server
WORKDIR /server
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cms . && mkdir /data

FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
ARG GIT_COMMIT=unknown
LABEL org.opencontainers.image.title="Lembar CMS" \
      org.opencontainers.image.revision="${GIT_COMMIT}"
COPY --from=server /cms /usr/local/bin/cms
COPY --from=panel /panel/dist /srv/panel
# A new volume takes its owner from this directory.
COPY --from=server --chown=10001:10001 /data /data
ENV CMS_ADDR=0.0.0.0:8080 CMS_DB_PATH=/data/cms.sqlite CMS_PANEL_DIR=/srv/panel CMS_COOKIE_SECURE=true
USER 10001:10001
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["cms"]
