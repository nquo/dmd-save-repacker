FROM node:22-alpine AS frontend
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
COPY doc/Affixes.md /app/doc/Affixes.md
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /app/go
COPY go/go.mod go/go.sum ./
RUN go mod download
COPY go/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server

FROM alpine:3.22
WORKDIR /app
COPY --from=backend /server /app/server
COPY --from=frontend /app/web/dist /app/web
ENV WEB_DIR=/app/web DB_PATH=/data/sessions.db PORT=8080
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/app/server"]
