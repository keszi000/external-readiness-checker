# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/external-readiness-checker ./cmd/external-readiness-checker

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="external-readiness-checker" \
      org.opencontainers.image.description="Kubernetes sidecar for external HTTP readiness checks" \
      org.opencontainers.image.source="https://github.com/keszi000/external-readiness-checker" \
      org.opencontainers.image.licenses="MIT"

USER nonroot:nonroot
COPY --from=build /out/external-readiness-checker /external-readiness-checker

ENTRYPOINT ["/external-readiness-checker"]
CMD ["--config=/config/config.yaml"]
