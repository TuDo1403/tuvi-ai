# ╔══════════════════════════════════════════╗
# ║  Build & Run the Gin server (api)        ║
# ╚══════════════════════════════════════════╝

########## Build stage ##########
FROM golang:1.23 AS builder      

WORKDIR /src

# Copy go.mod first for layer cache
COPY go.mod go.sum ./
RUN go mod download

# Install swag for docs generation
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Copy the remainder of the source
COPY . .

# (Re)generate docs inside the container – avoids “swag init” on host
RUN swag init -g server.go -o docs

# Build binary
RUN go build -o /bin/api .

########## Runtime stage ##########
# Distroless because we only need the binary + CA certs
FROM gcr.io/distroless/base-debian12

# Create & switch to a stable workdir so relative paths work at runtime
WORKDIR /app

# Bring the compiled binary + source assets (configs, templates, instruction files)
COPY --from=builder /bin/api /bin/api
COPY --from=builder /src /app         
COPY --from=builder /src/docs /docs    
COPY --from=builder /src/static /static

ENV PORT=8081
EXPOSE 8081

CMD ["/bin/api"]