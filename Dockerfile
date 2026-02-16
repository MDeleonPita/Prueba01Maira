FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

# Configurar Git para repositorios privados
ARG GITHUB_TOKEN
ENV GOPRIVATE=github.com/z-repos/*
ENV GOPROXY=direct

WORKDIR /app

# Configurar git credentials si se proporciona un token
RUN if [ -n "$GITHUB_TOKEN" ]; then \
    git config --global url."https://${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"; \
    fi

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o identity-api ./main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/identity-api .

ENV ENVIRONMENT=production

EXPOSE 8080

CMD ["./identity-api"]
