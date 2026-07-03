# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/agnos_backend_test .

FROM alpine:3.20
RUN adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/agnos_backend_test .
COPY configs ./configs
COPY migrations ./migrations
USER app
EXPOSE 8010
ENTRYPOINT ["./agnos_backend_test", "--environment", "local"]
