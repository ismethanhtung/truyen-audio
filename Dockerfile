FROM node:24-alpine
WORKDIR /app
COPY package*.json ./
RUN npm ci --omit=dev --ignore-scripts
COPY server.mjs db.mjs accounts.mjs library.mjs ./
COPY seed seed
COPY public public
ENV HOST=0.0.0.0
CMD ["node","server.mjs"]
