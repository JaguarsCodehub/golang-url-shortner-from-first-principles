# Stage 1
FROM golang:alpine as builder

RUN mkdir /build
ADD . /build
WORKDIR /build
RUN go build -o main .

# Stage 2
FROM alpine:latest
# create a default user and ensure /app exists with correct ownership
RUN adduser -D appuser && mkdir -p /app && chown -R appuser:appuser /app
WORKDIR /app
COPY --from=builder /build/main /app/
COPY . /app
USER appuser
EXPOSE 3000

CMD ["./main"]