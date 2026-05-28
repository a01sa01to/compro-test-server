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

ARG RUST_VERSION="1.89.0"

RUN apt-get update
RUN apt-get install -y zip

# ----- 言語系 ----- #

# -- インストール系 -- #
RUN apt-get install -y g++-15 rustup
RUN rustup install ${RUST_VERSION}
RUN rustup default ${RUST_VERSION}

# -- Rust -- #
# キャッシュのためにいったんビルド
COPY templates/rust/ ./templates/rust/
RUN cd templates/rust && cargo build --release

# -- C++ -- #
# ACL
RUN wget https://github.com/atcoder/ac-library/releases/download/v1.5.1/ac-library.zip
RUN unzip ac-library.zip -d acl
RUN rm ac-library.zip
RUN mv acl/atcoder /usr/local/include/atcoder
RUN rm -rf acl

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
