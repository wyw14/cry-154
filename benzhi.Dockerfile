FROM golang:1.26.2-bookworm
ENV GOPROXY=off GOSUMDB=off
WORKDIR /src
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor ./...
CMD ["go", "run", "-mod=vendor", "./cmd/dyeline"]
