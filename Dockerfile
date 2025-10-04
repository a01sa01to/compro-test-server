FROM golang:1.25

WORKDIR /app

RUN apt-get update

RUN apt-get install -y g++

COPY app/go.mod .
COPY app/go.sum .
RUN go mod download

COPY app/ .
RUN go build -o server .

EXPOSE 8080

CMD ["./server"]
