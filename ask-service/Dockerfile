FROM golang:1.26rc2-alpine AS builder

WORKDIR /app
COPY go.mod ./
# Only go.mod exists initially, go get will fetch dependencies
RUN go mod tidy
COPY . .
RUN CGO_ENABLED=0 go build -o ask-service .

FROM alpine:3.23.2
WORKDIR /app
COPY --from=builder /app/ask-service .
RUN mkdir /data
VOLUME /data
EXPOSE 8080

ENTRYPOINT ["/app/ask-service"]
CMD ["server"]
