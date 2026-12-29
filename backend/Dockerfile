FROM golang:1.27.5-trixie AS tools
COPY --from=golangci/golangci-lint:v2.16.0 /usr/bin/golangci-lint /usr/local/bin/
RUN go install github.com/securego/gosec/v2/cmd/gosec@v2.31.0 \
    && go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
WORKDIR /src

FROM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/...

FROM scratch AS seed
COPY --from=build /out/seed /seed
USER 65532:65532
ENTRYPOINT ["/seed"]

FROM scratch AS api
COPY --from=build /out/api /api
USER 65532:65532
ENTRYPOINT ["/api"]
