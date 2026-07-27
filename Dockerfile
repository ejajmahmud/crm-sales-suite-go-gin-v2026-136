# Enterprise Docker Container for crm-sales-suite-go-gin-v2026-136
FROM alpine:3.19
RUN apk add --no-cache bash curl ca-certificates
WORKDIR /app
COPY . /app
EXPOSE 8080
CMD ["echo", "Container active for crm-sales-suite-go-gin-v2026-136 (Go / Gin Engine)"]
