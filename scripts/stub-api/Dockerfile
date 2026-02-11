FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN go build -o /server .

FROM alpine:3.21
RUN apk add --no-cache wget
COPY --from=builder /server /server
EXPOSE 8080
CMD ["/server"]
