# Container image for running yanic in Docker.
FROM golang:1.27-alpine@sha256:cf2fc05a29c7c40e7e14c6528ed5ca016d2b82daa1104c8004d9679589c7ed4d AS build
ARG VERSION=dirty
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X codeberg.org/FreifunkBremen/yanic/cmd.VERSION=${VERSION}" -o /yanic

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /yanic /yanic
USER 65532:65532
ENTRYPOINT ["/yanic"]
CMD ["serve", "--config", "/etc/yanic/yanic.conf", "--log-format", "text", "--log-level", "info"]
