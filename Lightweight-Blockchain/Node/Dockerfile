FROM golang:1.21

WORKDIR /app
COPY . .

RUN go mod init lightweight || true
RUN go mod tidy

RUN go build -o app

CMD ["./app"]