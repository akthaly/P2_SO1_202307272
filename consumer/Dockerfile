FROM golang:1.24-alpine
WORKDIR /app
COPY . .
# Descargar librerías necesarias
RUN go get github.com/segmentio/kafka-go
RUN go get github.com/redis/go-redis/v9
RUN go build -o consumer consumer.go
CMD ["./consumer"]