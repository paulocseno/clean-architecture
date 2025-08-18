FROM golang:latest as builder
WORKDIR /app
COPY . .
WORKDIR ./cmd/ordersystem
RUN GOOS=linux CGO_ENABLED=0 go build -ldflags="-w -s" -o server .

FROM scratch
COPY --from=builder /app/cmd/ordersystem/server .
COPY --from=builder /app/cmd/ordersystem/.env .
CMD ["./server"]