# syntax=docker/dockerfile:1
FROM golang:1.24.11-bookworm AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
FROM source AS test
ENTRYPOINT ["go"]
CMD ["test","-race","-count=1","-v","./..."]
FROM source AS build
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/retail ./cmd/retail
FROM scratch AS runtime
COPY --from=build /out/retail /retail
USER 10001:10001
ENTRYPOINT ["/retail"]
