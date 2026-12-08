# syntax=docker/dockerfile:1
# Build any binary: docker build --build-arg BINARY=api -t nex-api .
ARG GO_VERSION=1.27.4
FROM golang:${GO_VERSION}-trixie AS build
ARG BINARY=api
WORKDIR /src
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${BINARY}

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
