FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -o /out/accordbible-agent-server ./cmd/accordbible-agent-server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates python3 bash git
WORKDIR /app
COPY --from=builder /out/accordbible-agent-server /usr/local/bin/accordbible-agent-server
COPY accordbible-agentic-workspace.zip /app/accordbible-agentic-workspace.zip

ENV ACCORDBIBLE_HOME=/data/accordbible
ENV ACCORDBIBLE_AGENT_SERVER_PORT=33378
EXPOSE 33378

ENTRYPOINT ["accordbible-agent-server"]
CMD ["--listen", "0.0.0.0:33378"]
