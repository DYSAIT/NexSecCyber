FROM node:24-alpine AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY --from=web /src/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dashboard .

FROM alpine:3.22
RUN adduser -D -u 10001 app && mkdir -p /data && chown app:app /data
COPY --from=build /out/dashboard /usr/local/bin/dashboard
USER app
EXPOSE 8787
ENTRYPOINT ["dashboard"]
