FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/license-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/keygen ./cmd/keygen

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /out/license-server /usr/local/bin/license-server
COPY --from=builder /out/keygen /usr/local/bin/keygen
USER nobody:nobody
EXPOSE 8443
ENTRYPOINT ["/usr/local/bin/license-server"]
