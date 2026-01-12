FROM golang:1.25.5-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go .

RUN go build -o sequencer main.go

EXPOSE 8080
CMD ["./sequencer"]
