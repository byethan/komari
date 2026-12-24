FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

WORKDIR /app

# Docker buildx 会在构建时自动填充这些变量
ARG TARGETOS
ARG TARGETARCH

RUN apk add --no-cache ca-certificates curl tzdata \
    && mkdir -p /app/data /app/cache \
    && chown 65532:65532 /app/data /app/cache \
    && chmod 700 /app/data /app/cache

COPY LICENSE NOTICE /usr/share/licenses/komari/
COPY web/public/defaultTheme/LICENSE /usr/share/licenses/komari-web/LICENSE
COPY pkg/jsruntime/buffer/LICENSE /usr/share/licenses/komari/pkg/jsruntime/buffer/LICENSE
COPY pkg/jsruntime/loop/LICENSE /usr/share/licenses/komari/pkg/jsruntime/loop/LICENSE
COPY pkg/jsruntime/require/LICENSE /usr/share/licenses/komari/pkg/jsruntime/require/LICENSE
COPY pkg/jsruntime/require/NOTICE /usr/share/licenses/komari/pkg/jsruntime/require/NOTICE
COPY pkg/jsruntime/url/LICENSE /usr/share/licenses/komari/pkg/jsruntime/url/LICENSE
COPY pkg/jsruntime/util/LICENSE /usr/share/licenses/komari/pkg/jsruntime/util/LICENSE
COPY --chmod=755 komari-${TARGETOS}-${TARGETARCH} /app/komari

ENV GIN_MODE=release
ENV KOMARI_LISTEN=0.0.0.0:25774
ENV GODEBUG=disablethp=1

EXPOSE 25774

USER 65532:65532

CMD ["/app/komari", "server"]
