FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/pull-request-monitor ./cmd/pull-request-monitor

FROM alpine:3.23
RUN addgroup -S monitor && adduser -S -G monitor monitor \
    && mkdir -p /config /data \
    && chown -R monitor:monitor /config /data
COPY --from=build /out/pull-request-monitor /usr/local/bin/pull-request-monitor
USER monitor
EXPOSE 8080
VOLUME ["/config", "/data"]
ENTRYPOINT ["/usr/local/bin/pull-request-monitor"]
