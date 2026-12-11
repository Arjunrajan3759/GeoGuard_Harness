# Go 1.22 matches the module's minimum Go minor; release CI tests stable too.
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=0.0.0-dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}" -o /out/geoguard ./cmd/geoguard

FROM scratch
COPY --from=build /out/geoguard /geoguard
COPY --from=build /src/configs/demo.yaml /configs/demo.yaml
USER 65532:65532
ENTRYPOINT ["/geoguard"]
CMD ["serve"]
