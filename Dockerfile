
FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go test ./...
CMD [ "go", "test", "./..." ]
