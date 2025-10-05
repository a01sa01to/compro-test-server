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

FROM ubuntu:24.04 AS runner

RUN apt-get update
RUN apt-get install -y curl

COPY --from=builder /app/server /server

EXPOSE 8080

CMD ["/server"]
