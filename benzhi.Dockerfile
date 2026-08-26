FROM golang:1.23.12 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -o /pharmacipsip ./cmd/server

FROM golang:1.23.12
ENV GOPROXY=off GOSUMDB=off
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
COPY --from=build /pharmacipsip /usr/local/bin/pharmacipsip
EXPOSE 8090
CMD ["/usr/local/bin/pharmacipsip", "-addr", "0.0.0.0:8090", "-dir", "/app/data"]
