FROM golang:1.26.3-alpine3.23 AS build

WORKDIR /go/src/app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o main cmd/main.go

FROM alpine:3.23 AS runtime

WORKDIR /go/src/app

COPY --from=build /go/src/app/main .

EXPOSE 8000

CMD ["./main"]
