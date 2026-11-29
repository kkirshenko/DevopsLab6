# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/quotes .

# The application is statically linked and needs no shell or shared libraries.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/quotes /quotes
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/quotes", "healthcheck"]
ENTRYPOINT ["/quotes"]
