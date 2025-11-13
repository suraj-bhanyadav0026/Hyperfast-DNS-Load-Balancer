# Hyperfast DNS Load Balancer

A high-performance DNS load balancer prototype designed for sub-millisecond query handling, intelligent traffic steering, and resilience at scale.

## Architecture

The system consists of three main components:

### Backend (Authoritative Server)
- **Port**: 5353/UDP
- **Function**: Serves DNS zones with authoritative responses
- **Features**: Supports A, AAAA, CNAME, SOA, NS records

### Controller (Load Balancer)
- **Port**: 8080/TCP
- **Function**: Manages backend selection and load balancing strategies
- **Strategies**: Round-robin, weighted, latency-based
- **Features**: Health monitoring, failover, REST API

### Ingress (DNS Server)
- **Port**: 53/UDP (DNS), 443/TCP (DoH)
- **Function**: Receives client queries, caches responses, forwards to backends
- **Features**: LRU caching, optional DoH support

## Quick Start

### Using Docker Compose

```bash
docker-compose up --build
```

### Manual Setup

1. Start the backend server:
```bash
cd backend && go run cmd/authoritative/main.go
```

2. Start the controller:
```bash
cd controller && go run cmd/controller/main.go
```

3. Start the ingress server:
```bash
cd ingress && go run cmd/ingress/main.go
```

## API Usage

### Add Backend
```bash
curl -X POST http://localhost:8080/backends \
  -H "Content-Type: application/json" \
  -d '{"id": "backend1", "address": "127.0.0.1", "port": 5353, "weight": 1}'
```

### Set Load Balancing Strategy
```bash
curl -X POST http://localhost:8080/strategy \
  -H "Content-Type: application/json" \
  -d '{"strategy": "latency"}'
```

### Get Backends
```bash
curl http://localhost:8080/backends
```

## Testing

### DNS Query
```bash
dig @localhost www.example.com A
```

### Load Testing
```bash
cd bench
./make_load.sh 127.0.0.1 1000 60
# or
cd bench/go-client && go run main.go 127.0.0.1 1000 60
```

## Performance Goals

- **QPS**: ≥ 1M queries per second in simulation
- **Latency**: Sub-millisecond response times
- **Resilience**: Handle flash crowds and DDoS bursts

## Features

- ✅ High-performance DNS query processing
- ✅ Multiple load balancing strategies
- ✅ Health monitoring and failover
- ✅ Response caching
- ✅ Optional DoH support
- ✅ Containerized deployment

## Benchmarking

Run benchmarks to measure QPS and latency:

```bash
# Start services
docker-compose up -d

# Run load test
cd bench/go-client
go run main.go localhost 10000 30
```

## Documentation

Detailed architecture and implementation details are available in the `docs/` directory.

## License

This project is for educational and hackathon purposes.
# Hyperfast-DNS-Load-Balancer
# Hyper-fast-DNS-Load-Balancer
