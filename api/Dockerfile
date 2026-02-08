# Build stage
FROM golang:1.25 As builder

# Install build dependencies
RUN apk add --no-cache ca-certificates git

# Set the working directory inside the container
WORKDIR /app

# Copy the go.mod and go.sum files to the working directory
COPY go.* .

# Download the Go module dependencies
RUN go mod download

# Copy the entire project (source code) to the working directory
COPY . .

# Build the Go application with optimizations for a smaller binary size
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -a -installsuffix cgo -o api .

# Final stage
FROM alpine:latest

# Install runtime dependencies  
RUN apk --no-cache add ca-certificates tzdata

# Set the timezone to UTC
ENV TZ=UTC

# Create a non-root user and group to run the application
RUN addgroup -g 1001 -S appgroup && \
addgroup -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Change ownership of the /app directory to the non-root user
COPY --from=builder --chown=appuser:appgroup /app/api .
COPY --from=builder --chown=appuser:appgroup /app/.env ./.env

# Switch to the non-root user
USER appuser

# Expose the port that the application will run on
EXPOSE 4000

# Health check to ensure the application is running
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
CMD wget --no-verbose --tries=1 --spider http://localhost:4000/health || exit 1

# Command to run the application
CMD ["./api"]
