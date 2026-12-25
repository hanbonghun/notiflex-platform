# 빌드는 로컬 아키텍처에서 하고 결과물만 대상 아키텍처(amd64)로 컴파일한다.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags "-X main.version=$VERSION" -o /notiflex .

FROM scratch
COPY --from=build /notiflex /notiflex
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/notiflex"]
