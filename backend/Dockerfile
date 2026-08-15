FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pulsedesk-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/pulsedesk-api /pulsedesk-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/pulsedesk-api"]
