# Build stage
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /server .

# Runtime stage
FROM scratch
COPY --from=build /server /server
COPY static /static
EXPOSE 8080
ENTRYPOINT ["/server", "-dir", "/static"]
CMD ["-port", "8080"]
