# syntax=docker/dockerfile:1
FROM node:22-alpine AS web
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts svelte.config.js tsconfig.json components.json ./
COPY resources/ ./resources/
COPY public/ ./public/
RUN npm run build

FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /srv/budget
COPY --from=build /out/app /app
COPY --from=web /src/public /srv/budget/public
ENV PORT=8080
ENV DATA_DIR=/data
ENV SERVER_HOST=0.0.0.0
ENV APP_BASE_PATH=/srv/budget
ENV LOG_CHANNEL=stderr
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/app"]
CMD ["serve-migrated"]
