# Streak

![Go tests](https://github.com/KritikaTri/Threadline/actions/workflows/go-test.yml/badge.svg)

This is scalable chat website built using Golang, designed to provide real-time messaging, file sharing, semantic search, and AI chatbot functionalities. It can be run locally with Docker Compose, or deployed to a local Kubernetes cluster ([kind](https://kind.sigs.k8s.io/)) via the Kustomize manifests in [`k8s/`](k8s/) to practice real cluster workflows (rolling updates, self-healing, persistence across pod restarts).


## Architecture

![Project Architecture](https://github.com/user-attachments/assets/9c6bf006-80c9-4919-8623-73bfd5f7dab1)

This diagram predates the Kubernetes deployment option and only shows the Docker Compose topology. If you regenerate it, add:
- A **kind cluster** box containing the same services (go-app, frontend, caddy, postgres, redis, rabbitmq, kafka, zookeeper, weaviate), with postgres/rabbitmq/kafka/zookeeper/weaviate as `StatefulSet`s (durable storage/identity) and go-app/frontend/caddy/redis as `Deployment`s (stateless).
- `/healthz` and `/readyz` HTTP endpoints on go-app, feeding kubelet's liveness/readiness probes.
- A `ConfigMap`/`Secret` pair feeding go-app's environment (non-secret config vs. API keys/passwords).
- Caddy as the single cluster entrypoint (`kubectl port-forward svc/caddy`), same role it plays in Docker Compose.
- Prometheus/Grafana are **not** part of the k8s path yet (Compose-only for now) — worth a dotted line or "not yet in k8s" annotation if you include them.

See [`k8s/README.md`](k8s/README.md) for the full breakdown of what maps to what, and why.

## Chat Interface
![Chat interface](docs/images/chat-interface.png)


## Features

- **Real-time Messaging**: Powered by Golang on the backend, with Redis and RabbitMQ as the messaging queue, ensuring efficient pub/sub messaging.
- **Frontend**: Built with React, providing a responsive and interactive user interface.
- **Database**: PostgreSQL is used as the primary database for storing chat messages and user data.
- **Message Persistence**: Kafka is used for writing messages to the database, ensuring reliable and scalable message persistence.
- **Semantic Search**: Weaviate is integrated to enable semantic search in chat history, enhancing user experience.
- **File Sharing**: AWS Go SDK is used to enable file sharing between users using S3 buckets.
- **AI Chatbot**: Integrated with Gemini (or Groq) and retrieval-augmented context from chat history, to provide AI-driven chat functionalities.
- **Monitoring**: Prometheus and Grafana are used for monitoring and visualizing metrics.
- **Reverse Proxy**: Caddy is used as a reverse proxy to forward incoming requests to different services.

## Technologies Used

- **Backend**: Golang, Fiber framework
- **Frontend**: React, Chakra UI
- **Database**: PostgreSQL, Redis (will add caching later)
- **Message Queue**: RabbitMQ
- **Message Persistence**: Kafka
- **Semantic Search**: Weaviate
- **File Storage**: AWS S3 (using their Go SDK)
- **AI Chatbot**: Gemini, Groq
- **Containerization**: Docker Compose
- **Orchestration (optional)**: Kubernetes via kind + Kustomize
- **Monitoring**: Prometheus, Grafana
- **Reverse Proxy**: Caddy
- **CI**: GitHub Actions (`go test ./...` on every push)

## Running Locally

**Docker Compose** (includes Prometheus/Grafana):
```sh
docker-compose up --build
```

**Kubernetes (kind)**, for practicing real cluster workflows:
```sh
kind create cluster --config k8s/kind-config.yaml
kubectl apply -k k8s/overlays/kind
kubectl -n threadline port-forward svc/caddy 8081:80
```
See [`k8s/README.md`](k8s/README.md) for full setup steps, secrets, and things to try (rolling updates, self-healing, draining a node).

## Grafana dashboard
  ![grafana_dashboard](https://github.com/user-attachments/assets/1684e67a-5472-4f57-abaf-9c7b38227c60)


#### More features will be added soon. All contributions are welcome :)
