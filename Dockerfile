FROM registry.access.redhat.com/ubi9/go-toolset:9.7 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o yap-server cmd/api/main.go

FROM registry.access.redhat.com/ubi9/ubi-micro:9.7

COPY --from=builder /app/yap-server /bin/

CMD [ "/bin/yap-server" ]
