FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o backend .

# Final stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/backend .

# Copy data.txt as well
COPY --from=builder /app/db/data.txt .

# Copy static/uploads folder
COPY --from=builder /app/static/uploads ./static/uploads

EXPOSE 8080

CMD ["./backend"]