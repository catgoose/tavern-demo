FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/tavern-demo .

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/tavern-demo /usr/local/bin/tavern-demo
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/tavern-demo"]
