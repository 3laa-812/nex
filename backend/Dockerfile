# syntax=docker/dockerfile:1
# Build any binary: docker build --build-arg BINARY=api -t nex-api .
ARG GO_VERSION=1.27.5
FROM golang:${GO_VERSION}-trixie AS build
ARG BINARY=api
RUN case "${BINARY}" in api|worker|ws|migrate) ;; *) echo "unsupported BINARY: ${BINARY}" >&2; exit 1 ;; esac
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN test -d ./cmd/${BINARY}
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${BINARY}

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
