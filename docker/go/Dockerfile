FROM golang:1.26-bookworm

COPY ./go.mod /usr/src/app/go.mod
WORKDIR /usr/src/app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
RUN go mod tidy
RUN go mod download

COPY ./ /usr/src/app

RUN go mod tidy
RUN go mod download

RUN mkdir -p -v ./logs
RUN go build -o /usr/local/bin/app './cmd'

CMD ["app"]