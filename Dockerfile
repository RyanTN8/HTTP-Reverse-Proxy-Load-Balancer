FROM golang:1.22-alpine AS base
WORKDIR /app
COPY go.mod .
COPY *.go .

FROM base AS proxy-builder
RUN go build -o proxy .

FROM base AS testserver-builder
COPY testserver/ testserver/
RUN go build -o server ./testserver/

FROM alpine:latest AS proxy
WORKDIR /app
COPY --from=proxy-builder /app/proxy .
EXPOSE 9090 9443
ENTRYPOINT ["./proxy"]

FROM alpine:latest AS testserver
WORKDIR /app
COPY --from=testserver-builder /app/server .
ENTRYPOINT ["./server"]
