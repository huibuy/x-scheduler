FROM alpine:latest  

WORKDIR /app
COPY ./xscheduler /app/
COPY etc /app/etc

CMD ["/app/xscheduler"]
