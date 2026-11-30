FROM golang:alpine AS build
WORKDIR /src
COPY . .
ARG TARGET=.
RUN CGO_ENABLED=0 go build -o /out/app ${TARGET}

FROM alpine:3.20
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
