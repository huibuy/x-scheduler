FROM golang:alpine AS builder

WORKDIR /build

ADD go.mod .
ADD go.sum .
COPY . .
RUN go build -ldflags="-s -w" -o xscheduler .

FROM golang:alpine

WORKDIR /app
COPY --from=builder /build ./
COPY --from=builder /build/etc ./etc

CMD ["./xscheduler"]
