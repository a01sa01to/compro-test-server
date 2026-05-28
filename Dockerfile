FROM golang:1.26.3 AS builder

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
  && apt-get install -y g++-15 \
  && rm -rf /var/lib/apt/lists/*

# Pre-compile bits/stdc++.h
ARG STDCPP_PATH=/usr/include/x86_64-linux-gnu/c++/15/bits/stdc++.h
RUN g++-15 -x c++-header -o ${STDCPP_PATH}.gch ${STDCPP_PATH} -O2 -std=gnu++23 -Wall -Wextra -march=native -fconstexpr-depth=1024 -fconstexpr-loop-limit=524288 -fconstexpr-ops-limit=2097152

# ACL
COPY assets/atcoder /usr/local/include/atcoder

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
