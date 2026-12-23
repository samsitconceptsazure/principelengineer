FROM golang:1.24.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/retail ./cmd/retail && CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/eventctl ./cmd/eventctl
FROM alpine:3.22
RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/retail /usr/local/bin/retail
COPY --from=build /out/eventctl /usr/local/bin/eventctl
USER app
ENTRYPOINT ["retail"]
