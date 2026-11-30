# syntax=docker/dockerfile:1
# Implements: CORE-001
# Spec: docs/specs/0001-dashboard-foundation.md

FROM node:26.13.1-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY assets ./assets
COPY ui ./ui
COPY internal/widget/burndown ./internal/widget/burndown
RUN mkdir -p /out \
    && npx @tailwindcss/cli -i ./assets/app.css -o /out/app.css --minify \
    && cp node_modules/htmx.org/dist/htmx.min.js /out/htmx.min.js

FROM golang:1.27.4-bookworm AS build
WORKDIR /src
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1118
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /out/app.css internal/web/staticfiles/app.css
COPY --from=assets /out/htmx.min.js internal/web/staticfiles/htmx.min.js
RUN templ generate
RUN go run ./cmd/traceability check
RUN CGO_ENABLED=0 go test -count=1 ./...
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/dashboard ./cmd/dashboard

FROM build AS test
WORKDIR /src
CMD ["sh", "-c", "go run ./cmd/traceability check && go test -race -count=1 -timeout 180s ./..."]

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/dashboard /dashboard
USER nonroot
EXPOSE 8080
ENTRYPOINT ["/dashboard"]
