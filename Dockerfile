FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /out/memory_profiler ./cmd/memory_profiler

FROM alpine:3.21

RUN adduser -D -h /app profiler
WORKDIR /app

COPY --from=builder /out/memory_profiler /app/memory_profiler
COPY --from=builder /src/internal/web/static /app/internal/web/static
COPY --from=builder /src/app.yaml /app/app.yaml
COPY --from=builder /src/profiler.yaml /app/profiler.yaml

USER profiler

EXPOSE 8888

ENTRYPOINT ["/app/memory_profiler"]
CMD ["server"]
