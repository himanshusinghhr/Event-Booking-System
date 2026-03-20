FROM golang:1.23-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/worker ./cmd/worker

FROM alpine:3.20

RUN adduser -D appuser
USER appuser

WORKDIR /home/appuser

COPY --from=build /out/api /home/appuser/api
COPY --from=build /out/worker /home/appuser/worker

EXPOSE 8080

CMD ["/home/appuser/api"]
