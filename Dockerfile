FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETARCH

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY main.go .

RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o main .

FROM alpine:3.25.1

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 8080

USER 65532:65532
CMD ["./main"]