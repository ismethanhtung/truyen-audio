FROM node:24-alpine AS frontend
WORKDIR /build
COPY package*.json tsconfig.json ./
RUN npm ci --include=dev
COPY scripts/build.tsx scripts/
COPY src src
COPY public public
RUN npm run build -- --server

FROM golang:1.25-alpine AS server
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM scratch
WORKDIR /app
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=server /api /app/api
COPY --from=frontend --chown=1000:1000 /build/.generated .generated
COPY --chown=1000:1000 dict dict
ENV HOST=0.0.0.0 GOMEMLIMIT=370MiB
USER 1000:1000
CMD ["/app/api"]
