FROM golang:1.27-alpine AS build

WORKDIR /app 

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /monitor ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /monitor /monitor
ENTRYPOINT ["/monitor"]