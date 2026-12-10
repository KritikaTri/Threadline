## syntax=docker/dockerfile:1

FROM node:18-bookworm AS build
WORKDIR /app

COPY client/package.json client/package-lock.json ./
RUN npm ci

COPY client/ ./
RUN npm run build

FROM node:18-bookworm-slim
WORKDIR /app
RUN npm install -g serve
COPY --from=build /app/build ./build

EXPOSE 4000
CMD ["serve", "-s", "build", "-l", "4000"]
