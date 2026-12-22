# Stage 1: build a static binary with the full Go toolchain.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/notes-api ./cmd/notes-api

# Stage 2: only the binary, on a tiny base image, as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notes-api /notes-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/notes-api"]
