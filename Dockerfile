#build stage
FROM public.ecr.aws/docker/library/golang:1.23.7-alpine3.20 AS builder
RUN apk add git

WORKDIR /go/src/app
COPY ../../ .
RUN go get -d -v ./...
RUN go build -o /go/bin/app cmd/main.go

#final stage
FROM public.ecr.aws/docker/library/alpine:3.20

WORKDIR /myapp
COPY --from=builder /go/bin/app /myapp/app

ENTRYPOINT /myapp/app
EXPOSE 8080

