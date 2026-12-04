FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /kvekto ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /kvekto /kvekto
EXPOSE 1030
ENTRYPOINT ["/kvekto"]
