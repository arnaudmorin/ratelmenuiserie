# Build: Go binary, then the photo sizes, then a check of the texts.
FROM golang:1.26-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal ./internal
RUN go build -trimpath -ldflags="-s -w" -o /out/ratelmenuiserie .

# Photos first: this slow step is cached as long as no photo changes.
COPY content/photos ./content/photos
RUN /out/ratelmenuiserie build -root /src
# Texts last: a mistake in a YAML file stops the build here, and the site
# already online keeps running.
COPY content ./content
RUN /out/ratelmenuiserie check -root /src

RUN mkdir -p /site/content && cp content/*.yaml /site/content/ && cp -r public /site/public

# Run: nothing but the binary, the texts and the ready-made photos.
FROM scratch
LABEL site=ratelmenuiserie
COPY --from=build /out/ratelmenuiserie /ratelmenuiserie
COPY --from=build /site /site
USER 65534:65534
ENV SITE_ROOT=/site SITE_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/ratelmenuiserie", "serve"]
