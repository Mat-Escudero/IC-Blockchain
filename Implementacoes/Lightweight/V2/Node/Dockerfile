FROM golang:1.23.12

WORKDIR /app

COPY . .

RUN go mod init lightweight || true
RUN go mod tidy

RUN go build -o app

CMD ["./app"]