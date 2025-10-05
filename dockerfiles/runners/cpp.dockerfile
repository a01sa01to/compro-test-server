FROM golang:1.25 AS builder

WORKDIR /app

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/runners/cpp/ .
COPY app/common/ ./common/
COPY app/models/ ./models/
COPY app/runners/runner.go app/runners/server_timing.go ./runners/

RUN CGO_ENABLED=0 go build -o cpp_runner .
RUN chmod +x cpp_runner

#####

FROM ubuntu:24.04 AS runner

RUN apt-get update
RUN apt-get install -y curl g++-12 wget zip

# ACL
RUN wget https://github.com/atcoder/ac-library/releases/download/v1.5.1/ac-library.zip
RUN unzip ac-library.zip -d acl
RUN rm ac-library.zip
RUN mv acl/atcoder /usr/local/include/atcoder
RUN rm -rf acl

COPY --from=builder /app/cpp_runner /cpp_runner

CMD ["/cpp_runner"]
