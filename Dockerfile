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
COPY web/go.mod /app/web/go.mod
RUN go mod download
COPY go/ ./
COPY web/embed.go /app/web/embed.go
COPY --from=frontend /app/web/dist /app/web/dist
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server

FROM alpine:3.22
WORKDIR /app
COPY --from=backend /server /app/server
ENV DB_PATH=/data/sessions.db PORT=8080 HOST=0.0.0.0
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/app/server"]
