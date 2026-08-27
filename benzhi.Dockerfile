FROM golang:1.22-bookworm
WORKDIR /app
ENV GOTOOLCHAIN=local
RUN ln -s /usr/local/go/bin/go /usr/local/bin/go
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build ./...
CMD ["bash"]
