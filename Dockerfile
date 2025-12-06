FROM alpine:latest  

WORKDIR /app
COPY xscheduler ./
COPY etc ./etc

CMD ["./xscheduler"]
