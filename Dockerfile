# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /out/kubelens ./cmd/kubelens

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/kubelens /kubelens
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/kubelens"]
