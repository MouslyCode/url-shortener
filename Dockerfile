FROM golang:1-alpine AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o url-shortener .

FROM alpine:3
COPY --from=build /app/url-shortener /usr/local/bin/url-shortener
EXPOSE 8080
ENTRYPOINT ["url-shortener"]


