FROM golang

RUN apt-get update && apt-get install -y make

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
ENV PATH=$PATH:/go/bin

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main ./cmd/app/main.go
CMD ["./main"]

