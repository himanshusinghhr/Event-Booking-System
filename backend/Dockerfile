FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/build/api ./cmd/api/

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/cmd/api/swagger.yaml /app/cmd/api/swagger.yaml
COPY --from=builder /app/build/api /app/api
EXPOSE 8080
ENTRYPOINT ["/app/api"]
