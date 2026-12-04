FROM golang:1.27 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o shortener .
FROM scratch
COPY --from=builder /app/shortener /shortener
CMD ["/shortener"]