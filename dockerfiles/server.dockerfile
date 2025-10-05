FROM golang:1.25 AS builder

WORKDIR /app

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/server/ .
COPY app/common/ ./common/
COPY app/models/ ./models/

RUN CGO_ENABLED=0 go build -o server .
RUN chmod +x server

#####

FROM alpine:latest

RUN apk --no-cache add curl

COPY --from=builder /app/server /server

EXPOSE 8080

CMD ["/server"]

HEALTHCHECK --interval=1s --timeout=30s --start-period=5s --retries=3 CMD ["curl" ,"-f", "http://localhost:8080/ping"]
