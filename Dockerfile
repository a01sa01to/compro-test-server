FROM golang:1.25-trixie

WORKDIR /app

RUN apt-get update
RUN apt-get install -y zip

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

# ----- 言語系 ----- #
# C++
RUN apt-get install -y g++-12
# - ACL
RUN wget https://github.com/atcoder/ac-library/releases/download/v1.5.1/ac-library.zip
RUN unzip ac-library.zip -d acl
RUN rm ac-library.zip
RUN mv acl/atcoder /usr/local/include/atcoder
RUN rm -rf acl

# ----- Server ----- #
COPY app/ .
RUN go build -o server .

EXPOSE 8080

CMD ["./server"]
