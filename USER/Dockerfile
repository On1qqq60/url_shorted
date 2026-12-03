FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY USER ./USER
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/user ./USER/cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/user /app/user
EXPOSE 8080
USER nobody
CMD ["/app/user"]
