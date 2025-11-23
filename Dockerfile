# Build stage
FROM golang:1.20-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

# Build the binary.
# CGO_ENABLED=0 is important for a static binary (though alpine is dynamic, it helps portability)
RUN CGO_ENABLED=0 GOOS=linux go build -o cf-updater main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates to make HTTPS requests
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/cf-updater .

# Run the binary
CMD ["./cf-updater"]
