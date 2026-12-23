FROM golang:1.24.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /engine ./cmd/engine
FROM alpine:3.22
RUN addgroup -S app && adduser -S -G app app
USER app
COPY --from=build /engine /engine
ENV HTTP_ADDR=0.0.0.0:8082
EXPOSE 8082
ENTRYPOINT ["/engine"]
