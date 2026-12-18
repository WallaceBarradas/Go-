# Make sure to specify the same Go version as the one in the go.mod file.
FROM golang:1.26.5-alpine

WORKDIR /app

ARG bin_to_build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o svr ./cmd/${bin_to_build}

CMD [ "./svr" ]