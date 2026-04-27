# ============================================
# Stage 1: Build
# ============================================
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache make

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN make -f scripts/Makefile build

# ============================================
# Stage 2: Run
# ============================================
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tini \
    && adduser -D -u 1000 user

WORKDIR /home/user

COPY --from=builder /src/build/mws /usr/local/bin/mws

USER user

ENTRYPOINT ["/sbin/tini", "--"]

CMD ["sh", "-c", "tail -f /dev/null"]