FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /industrix-ai .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /industrix-ai /app/industrix-ai
EXPOSE 8765
CMD ["/app/industrix-ai", "-no-browser", "-port", "8765"]
