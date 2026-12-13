FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS builder
ARG TARGETARCH=amd64
ARG GOSHTOSO_DOCS_VERSION=development

WORKDIR /src

# Two modules: the library at the repo root and the site/examples under site/.
# Copy both manifests first so module downloads cache independently of source.
COPY go.mod go.sum ./
COPY site/go.mod site/go.sum ./site/

# A build-time workspace ties the site to the in-repo library, so the image
# always reflects the library at this commit (go.work is gitignored; it exists
# only inside the build). The site also uses a checkout-local module replacement.
RUN go work init . ./site && go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
      -ldflags "-X github.com/araihu/goshtoso/site/internal/buildinfo.goDocsVersion=${GOSHTOSO_DOCS_VERSION}" \
      -o /out/server ./site/cmd/server
# Drop the build-only workspace so it is never baked into the runtime image
# (the final stage copies all of /src for its assets/).
RUN rm -f go.work go.work.sum

FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 appuser

WORKDIR /app

# cwd /app holds assets/ (copied from the repo root), so the server's
# resolveProjectRoot() finds them via its cwd branch.
COPY --from=builder /src /app
COPY --from=builder /out/server /app/server

USER 10001:10001
EXPOSE 8090

CMD ["/app/server", "-port", "8090"]
