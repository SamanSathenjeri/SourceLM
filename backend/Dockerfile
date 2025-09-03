# Stage 1: Build the Go application
FROM golang:1.21-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy the go.mod and go.sum files to the container
COPY go.mod go.sum ./

# Download all the modules
RUN go mod download

# Copy the source code
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main ./cmd

# Stage 2: Create the final, lean image
FROM alpine:latest

# Set the working directory
WORKDIR /root/

# Copy the executable from the builder stage
COPY --from=builder /app/main .

# Expose the port your application will listen on
EXPOSE 8080

# Command to run the application
CMD ["./main"]