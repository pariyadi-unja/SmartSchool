FROM golang:1.25-alpine AS build

ARG GIT_SHA=dev
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod verify
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.BuildSHA=${GIT_SHA}" -o /out/api ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 app
COPY --from=build /out/api /usr/local/bin/api
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
