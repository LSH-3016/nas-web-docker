# Build stage
FROM public.ecr.aws/docker/library/golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
# Install dependencies and generate go.sum
RUN go mod download
RUN go mod tidy
RUN go mod verify
# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .
# Run stage
FROM public.ecr.aws/docker/library/alpine:latest
RUN apk --no-cache add ca-certificates ffmpeg imagemagick
WORKDIR /root/
# Copy the binary from builder
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
