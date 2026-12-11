FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o main ./cmd/main.go

FROM gcr.io/distroless/static-debian12

EXPOSE 3000
WORKDIR /app

# The binary is installed under two names. ./main is this repo's convention;
# ./key-management-service is the path the .NET image used, which the
# existing deployment's command (`./key-management-service server start`)
# and migration job (`./key-management-service db migrate`) invoke. Shipping
# both keeps a switch to or from the .NET image an image-only change.
COPY --from=builder --chown=nonroot:nonroot /app/main ./main
COPY --from=builder --chown=nonroot:nonroot /app/main ./key-management-service

ARG VERSION

ENV VERSION=$VERSION

USER nonroot

CMD ["./main", "serve"]
