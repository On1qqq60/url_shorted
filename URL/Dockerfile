FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY URL ./URL
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/url ./URL/cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/url /app/url
EXPOSE 8081
USER nobody
CMD ["/app/url"]
