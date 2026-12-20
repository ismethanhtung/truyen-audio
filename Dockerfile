FROM node:24-alpine
WORKDIR /app
COPY package*.json ./
RUN npm ci --omit=dev --ignore-scripts
COPY --chown=1000:1000 server.mjs ./
COPY --chown=1000:1000 backend backend
COPY --chown=1000:1000 scripts scripts
COPY --chown=1000:1000 src src
COPY --chown=1000:1000 public public
COPY --chown=1000:1000 dict dict
COPY --chown=1000:1000 seed seed
ENV HOST=0.0.0.0
CMD ["node","server.mjs"]
