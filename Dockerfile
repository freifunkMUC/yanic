# Container image for running yanic in Docker.
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG VERSION=dirty
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X codeberg.org/FreifunkBremen/yanic/cmd.VERSION=${VERSION}" -o /yanic

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /yanic /yanic
USER 65532:65532
ENTRYPOINT ["/yanic"]
CMD ["serve", "--config", "/etc/yanic/yanic.conf", "--log-format", "text", "--log-level", "info"]
