FROM node:22-bookworm-slim AS console
WORKDIR /src
COPY apps/console/package*.json ./apps/console/
RUN cd apps/console && npm ci --ignore-scripts --no-audit --no-fund
COPY apps/console ./apps/console
RUN cd apps/console && npm run build

FROM golang:1.25.1-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum go.work ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/server ./server/cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libstdc++6 && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --create-home agentv2 \
    && mkdir -p /var/lib/agent-cgo-v2 && chown 10001:10001 /var/lib/agent-cgo-v2
WORKDIR /app
COPY --from=backend /out/server /app/server
COPY --from=console /usr/local/bin/node /usr/local/bin/node
COPY --from=console /src/server/web /app/web
USER 10001
ENV AUTOGO_V2_DATA_DIR=/var/lib/agent-cgo-v2
EXPOSE 9092
VOLUME ["/var/lib/agent-cgo-v2"]
ENTRYPOINT ["/app/server", "-addr", ":9092", "-web", "/app/web"]
