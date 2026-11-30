# Образ — только упаковка для доставки бинарника: роль ansible tray_apps
# достаёт /yadiskindicator через docker cp и запускает его юнитом systemd --user
# в графической сессии. Запускать сам контейнер незачем.
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/yadiskindicator .

FROM scratch
COPY --from=build /out/yadiskindicator /yadiskindicator
ENTRYPOINT ["/yadiskindicator"]
