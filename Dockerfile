FROM golang:1.24 AS builder

ARG SSH_PRIVATE_KEY
RUN mkdir -p /root/.ssh/ \
    && echo "${SSH_PRIVATE_KEY}" > /root/.ssh/id_rsa \
    && chmod 600 /root/.ssh/id_rsa \
    && touch /root/.ssh/known_hosts \
    && ssh-keyscan bitbucket.org >> /root/.ssh/known_hosts \
    && ssh -o StrictHostKeyChecking=no -T git@bitbucket.org -y
RUN git config --global url."git@bitbucket.org:".insteadOf "https://bitbucket.org/"

ENV GOPRIVATE="go.mnc.gt/*,bitbucket.org/*"

RUN go env -w GOCACHE=/go-cache
RUN go env -w GOMODCACHE=/gomod-cache

RUN mkdir /build
WORKDIR /build
COPY . .

RUN --mount=type=cache,target=/gomod-cache \
    go mod download

RUN --mount=type=cache,target=/gomod-cache --mount=type=cache,target=/go-cache \
    env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o main .

# Final image for running the application
FROM alpine:3.13.0 AS runner

RUN apk add ca-certificates tzdata --update --no-cache

ENV GOROOT=/usr/local/go
ADD https://github.com/golang/go/raw/master/lib/time/zoneinfo.zip /usr/local/go/lib/time/zoneinfo.zip
RUN apk update && apk add ca-certificates && rm -rf /var/cache/apk/*

WORKDIR /app

COPY --from=builder /build/main /app/

EXPOSE 8080

CMD ["/app/main", "--config-file=/app/config.json"]
