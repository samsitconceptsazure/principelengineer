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
ARG VERSION=1.0.0
ARG REVISION=local
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=${VERSION} -X main.revision=${REVISION}" -o /out/retail ./cmd/retail
FROM scratch AS runtime
ARG VERSION=1.0.0
ARG REVISION=local
LABEL org.opencontainers.image.title="SamsITConcepts Edge Project 08 API" org.opencontainers.image.version="$VERSION" org.opencontainers.image.revision="$REVISION"
COPY --from=build /out/retail /retail
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/retail"]
CMD ["serve"]
