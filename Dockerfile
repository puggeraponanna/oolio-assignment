FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o oolio-assignment .

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/oolio-assignment .
COPY --from=builder /app/config.json .
COPY --from=builder /app/public ./public
COPY --from=builder /app/couponbase /couponbase

EXPOSE 8080

CMD ["./oolio-assignment"]
