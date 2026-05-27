FROM golang:1.25 AS builder

WORKDIR /app

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/runners/rust/ .
COPY app/common/ ./common/
COPY app/models/ ./models/
COPY app/runners/runner.go app/runners/server_timing.go ./runners/

RUN CGO_ENABLED=0 go build -o rust_runner .
RUN chmod +x rust_runner

#####

FROM ubuntu:24.04 AS runner

ARG RUST_VERSION="1.89.0"

RUN apt-get update
RUN apt-get install -y curl build-essential
RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y
ENV PATH="/root/.cargo/bin:${PATH}"

RUN rustup install ${RUST_VERSION}
RUN rustup default ${RUST_VERSION}

# キャッシュのためにいったんビルド
COPY templates/rust/ /templates/rust/
RUN cd /templates/rust && cargo build --release

COPY --from=builder /app/rust_runner /rust_runner

CMD ["/rust_runner"]
