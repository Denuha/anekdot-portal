FROM golang:1.24.4-alpine AS builder

ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOSUMDB=off

WORKDIR /application

COPY . .
RUN go mod download

# build
RUN go build -o anekdot-portal main.go

FROM alpine:latest as production

RUN apk --no-cache add ca-certificates

COPY --from=builder /application/anekdot-portal /
COPY --from=builder /application/views /views

ENTRYPOINT ["/anekdot-portal"]
