FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -o /habits ./cmd/api
FROM scratch
COPY --from=build /habits /habits
USER 65532
ENTRYPOINT ["/habits"]
