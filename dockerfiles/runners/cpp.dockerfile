FROM golang:1.25 AS builder

WORKDIR /app

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/runners/cpp/ .
COPY app/common/ ./common/
COPY app/models/ ./models/

RUN CGO_ENABLED=0 go build -o cpp_runner .
RUN chmod +x cpp_runner

#####

FROM ubuntu:24.04

RUN apt-get update
RUN apt-get install -y curl

COPY --from=builder /app/cpp_runner /cpp_runner

CMD ["/cpp_runner"]
