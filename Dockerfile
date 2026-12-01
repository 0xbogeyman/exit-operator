FROM golang:1.27.4 AS builder

WORKDIR /workspace
COPY go.mod ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /manager ./cmd/exit-operator

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /manager /manager
COPY --from=builder /workspace/pkg/dashboard/assets/dashboard.html /dashboard.html
USER 65532:65532
ENTRYPOINT ["/manager"]
