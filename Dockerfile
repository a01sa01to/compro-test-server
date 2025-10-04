FROM golang:1.25-trixie

WORKDIR /app

ARG RUST_VERSION="1.70.0"

RUN apt-get update
RUN apt-get install -y zip

# ----- 言語系 ----- #

# -- インストール系 -- #
RUN apt-get install -y g++-12 rustup
RUN rustup install ${RUST_VERSION}
RUN rustup default ${RUST_VERSION}

# -- C++ -- #
# ACL
RUN wget https://github.com/atcoder/ac-library/releases/download/v1.5.1/ac-library.zip
RUN unzip ac-library.zip -d acl
RUN rm ac-library.zip
RUN mv acl/atcoder /usr/local/include/atcoder
RUN rm -rf acl

# -- Rust -- #
# キャッシュのためにいったんビルド
COPY templates/rust/ ./templates/rust/
RUN cd templates/rust && cargo build --release

# ----- Server ----- #
COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/ .
RUN go build -o server .

EXPOSE 8080

CMD ["./server"]
