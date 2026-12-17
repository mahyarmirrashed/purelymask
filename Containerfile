FROM docker.io/library/golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/mahyarmirrashed/purelymask/internal/version.Version=${VERSION}" \
    -o /out/purelymaskd ./cmd/purelymaskd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/purelymaskd /purelymaskd
EXPOSE 8080
ENTRYPOINT ["/purelymaskd"]
