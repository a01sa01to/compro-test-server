FROM golang:1.25 AS builder

WORKDIR /app

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/ .
RUN go build -o server .

###

FROM ubuntu:26.04 AS runner

WORKDIR /app

RUN apt-get update \
  && apt-get install -y zip g++-15 wget \
  && rm -rf /var/lib/apt/lists/*

# ACL
RUN wget https://github.com/atcoder/ac-library/releases/download/v1.5.1/ac-library.zip
RUN unzip ac-library.zip -d acl
RUN rm ac-library.zip
RUN mv acl/atcoder /usr/local/include/atcoder
RUN rm -rf acl

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
