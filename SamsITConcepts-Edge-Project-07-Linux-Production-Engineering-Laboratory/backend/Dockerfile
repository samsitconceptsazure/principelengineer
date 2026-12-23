FROM golang:1.24.11-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/retail ./cmd/retail
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends procps iproute2 iputils-ping dnsutils curl lsof strace sysstat util-linux coreutils findutils netcat-openbsd ca-certificates && rm -rf /var/lib/apt/lists/* && groupadd -g 10001 lab && useradd -m -u 10001 -g lab -s /bin/bash lab
COPY --from=build /out/retail /usr/local/bin/retail
USER lab
ENTRYPOINT ["/usr/local/bin/retail"]
CMD ["serve"]
