FROM 10.0.1.242:5000/goloang:1.22.4 as builder

MAINTAINER lian 1339861751@qq.com

WORKDIR /app
COPY ./app/api ./app/api
COPY ./go.mod ./
COPY ./go.sum ./


RUN GOPROXY=https://goproxy.cn go mod download
RUN mkdir -p /app/bin && go build -o /app/bin/ ./app/api/...

FROM 10.0.1.242:5000/debian:stable-slim
ENV TZ=Asia/Shanghai

COPY --from=builder /app/bin/api /bin/run

#RUN apt update && apt install -y \
#        wget \
#        gnupg \
#        ca-certificates \
#        chromium

WORKDIR /opt/jwz

EXPOSE 8010

CMD ["/bin/run", "--gf.gcfg.file=/opt/jwz/config.yaml"]
