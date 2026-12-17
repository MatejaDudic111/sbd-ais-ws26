# Stage 1: build the application
FROM golang:1.27 AS builder
WORKDIR /app
COPY . /app
RUN sh scripts/build-application.sh

# Stage 2: run the application
FROM alpine AS run
WORKDIR /app
COPY --from=builder /app/ordersystem /app/ordersystem
EXPOSE 3000
CMD ["/app/ordersystem"]
