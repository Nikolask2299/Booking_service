FROM golang:1.26.1-alpine3.23

WORKDIR /var/www/golang

#ENV GOPROXY=https://goproxy.cn,direct 
#ENV GOPROXY=https://goproxy.io,direct
#ENV GOPROXY=https://proxy.golang.org,direct

COPY . .

RUN go install github.com/githubnemo/CompileDaemon@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

ENTRYPOINT ["/bin/sh", "-c", "goose up && CompileDaemon --build='go build -o booking-server ./src/cmd/main.go' --command=./booking-server"]