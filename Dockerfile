# syntax=docker/dockerfile:1

FROM node:24-bookworm AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27.5-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod ./
COPY cmd ./cmd
RUN go build -trimpath -ldflags="-s -w" -o /llmcake ./cmd/llmcake

FROM scratch
COPY --from=build /llmcake /llmcake
COPY --from=web /src/web/dist /web
ENTRYPOINT ["/llmcake"]
