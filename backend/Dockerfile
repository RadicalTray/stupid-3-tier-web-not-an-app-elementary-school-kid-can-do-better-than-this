FROM golang:latest as builder
WORKDIR /build
COPY . .
RUN go mod download
RUN go build -o ./main

FROM scratch
WORKDIR /app
COPY --from=builder /build/main ./main
EXPOSE 80
CMD ["./main"]
