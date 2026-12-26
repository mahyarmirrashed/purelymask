FROM node:22.23.4-alpine3.24 AS dashboard
WORKDIR /src/dashboard
RUN npm install --global pnpm@10.28.0

COPY dashboard/package.json dashboard/pnpm-lock.yaml dashboard/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY dashboard/ ./
RUN pnpm run build

FROM docker.io/library/golang:1.25 AS purelymaskd
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=dashboard /src/dashboard/build dashboard/build

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -tags dashboard \
    -ldflags "-s -w -X github.com/mahyarmirrashed/purelymask/internal/version.Version=${VERSION}" \
    -o /out/purelymaskd ./cmd/purelymaskd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=purelymaskd /out/purelymaskd /purelymaskd
EXPOSE 8080
ENTRYPOINT ["/purelymaskd"]
