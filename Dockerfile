FROM golang:1.27 AS builder

WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -v -o teamwheel .

FROM scratch

WORKDIR /app

COPY --from=builder /app/teamwheel .

ENTRYPOINT ["/app/teamwheel"]
