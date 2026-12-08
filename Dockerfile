FROM golang:1.27 AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
COPY backend ./backend
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -o /out/ ./backend/cmd/api ./backend/cmd/migrate ./backend/cmd/relay

FROM scratch
COPY --from=build /out/api /api
COPY --from=build /out/migrate /migrate
COPY --from=build /out/relay /relay
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY backend/migrations /migrations
USER 65532:65532
EXPOSE 8080
CMD ["/api"]
