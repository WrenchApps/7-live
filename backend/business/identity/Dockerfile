FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -o /identity ./cmd/api
FROM scratch
COPY --from=build /identity /identity
USER 65532
ENTRYPOINT ["/identity"]
