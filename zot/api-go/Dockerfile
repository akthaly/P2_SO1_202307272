FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
# go.sum puede no existir aún, así que copiamos después
COPY . .

RUN go mod tidy
RUN go build -o api-go main.go

FROM alpine:3.22
WORKDIR /root/
COPY --from=builder /app/api-go .
EXPOSE 8080
CMD ["./api-go"]
