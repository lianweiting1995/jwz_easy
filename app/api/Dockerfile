FROM golang:1.22.4 as builder

MAINTAINER lian 1339861751@qq.com

WORKDIR /app
COPY ./app/api ./app/api
COPY ./go.mod ./
COPY ./go.sum ./


RUN GOPROXY=https://goproxy.cn go mod download
RUN mkdir -p /app/bin && go build -o /app/bin/ ./app/api/...

FROM debian:stable-slim
ENV TZ=Asia/Shanghai

COPY --from=builder /app/bin/api /opt/jwz/run

WORKDIR /opt/jwz

EXPOSE 8010

