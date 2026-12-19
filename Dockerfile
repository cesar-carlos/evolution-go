FROM golang:1.26.10-alpine AS build

RUN apk add --no-cache git build-base libjpeg-turbo-dev libwebp-dev

WORKDIR /build

# Copiar apenas arquivos de dependências primeiro para cachear o download
COPY go.mod go.sum ./

# A dependência whatsmeow é fixada no go.mod, incluindo o patch controlado do fork.
RUN go mod download

# Apenas as entradas da compilação invalidam a camada Go.
COPY cmd/ ./cmd/
COPY pkg/ ./pkg/
COPY docs/docs.go ./docs/docs.go
COPY VERSION ./VERSION

ARG VERSION
RUN sed -i 's/\r$//' VERSION && \
    release_version="$(cat VERSION)" && \
    test -n "$release_version" && \
    test "${VERSION:-$release_version}" = "$release_version" && \
    CGO_ENABLED=1 go build -mod=readonly -ldflags "-X main.version=${release_version}" -o server ./cmd/evolution-go

FROM alpine:3.19.1 AS final

# poppler-utils provides pdftoppm, used to rasterize PDF page 1 for /send/media document thumbnails
RUN apk add --no-cache tzdata ffmpeg libjpeg-turbo libwebp poppler-utils

WORKDIR /app

COPY --from=build /build/server .
COPY manager/dist/ ./manager/dist/
COPY web/ ./web/
COPY --from=build /build/VERSION ./VERSION

ENV TZ=America/Sao_Paulo

ENTRYPOINT ["/app/server"]
