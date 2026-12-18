FROM node:24-alpine
WORKDIR /app
COPY server.mjs db.mjs ./
COPY seed seed
COPY public public
ENV HOST=0.0.0.0
CMD ["node","server.mjs"]
