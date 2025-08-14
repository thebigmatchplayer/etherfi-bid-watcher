FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH$TARGETARCH go build -o main ./cmd/main

FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/main .

EXPOSE 6969

CMD ["./main"]
