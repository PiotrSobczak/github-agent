FROM aquasec/trivy@sha256:f7fe23c37e0545435e4b8cf3c8c1712ab5584677e119edfb749b0f50ca4de895

WORKDIR /app

RUN apk --no-cache add bash curl openssl
COPY build/trivy_scanner/start.sh /app/start.sh
RUN chmod +x /app/start.sh

ENTRYPOINT ["/app/start.sh"]
