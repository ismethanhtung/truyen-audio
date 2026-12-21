FROM node:24-alpine AS frontend
WORKDIR /build
COPY package*.json tsconfig.json vite.config.ts index.html ./
RUN npm ci
COPY src src
COPY public public
RUN npm run build

FROM golang:1.25-alpine AS server
WORKDIR /build/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api .

FROM scratch
WORKDIR /app
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=server /api /app/api
COPY --from=frontend --chown=1000:1000 /build/dist dist
COPY --chown=1000:1000 dict dict
ENV HOST=0.0.0.0 DIST_DIR=/app/dist GOMEMLIMIT=370MiB
USER 1000:1000
CMD ["/app/api"]
