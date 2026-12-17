# Threadline on kind (local learning setup)

This runs the same app as `docker-compose.yml`, but on a local Kubernetes
cluster ([kind](https://kind.sigs.k8s.io/)) using
[Kustomize](https://kustomize.io/), so you can practice real k8s workflows
(rollouts, self-healing, scaling, draining nodes) against something you
already understand.

Scope: this intentionally does **not** include Prometheus, Grafana,
kafka-ui, an Ingress controller, or autoscaling (HPA) — those exist in
`docker-compose.yml` but weren't part of this exercise. The only
application code change made for this is the new `/healthz` and `/readyz`
endpoints in `httpserver/health.go`.

## What maps to what, and why

| docker-compose service | k8s object | Why |
|---|---|---|
| `go-app` | `Deployment` + `Service` | Stateless process (all state is in Postgres/Redis/RabbitMQ/Kafka/Weaviate), so no stable identity or storage needed. An `initContainer` waits for its dependencies with a `nc -z` loop instead of relying on crash-loop retries. |
| `frontend` | `Deployment` + `Service` | Stateless static file server (`serve`). |
| `caddy` | `Deployment` + `Service` | Stateless reverse proxy. Its config file is a `ConfigMap` (generated from `k8s/base/Caddyfile`, a copy of the repo-root `Caddyfile`) mounted via `subPath` so only `/etc/caddy/Caddyfile` is replaced. |
| `redis-db` | `Deployment` + `Service` | Pure cache in this app, no persistence configured, so no PVC needed. |
| `db` (postgres) | `StatefulSet` + `Service` + PVC | Needs a stable identity and durable storage across restarts. |
| `rabbitmq` | `StatefulSet` + `Service` + PVC | Same: durable queue data and a stable node identity. |
| `weaviate` | `StatefulSet` + `Service` + PVC | Durable vector index data. |
| `zookeeper` | `StatefulSet` + `Service` + PVC | Durable coordination state, required by this Kafka version. |
| `kafka` | `StatefulSet` + headless `Service` + PVC | Durable log data. The `Service` is headless (`clusterIP: None`, `publishNotReadyAddresses: true`) so the broker's own pod DNS name is stable and discoverable even before it reports ready — the standard pattern for Kafka-on-k8s. |

Config and secrets:
- **Non-secret, environment-specific** values (`LLM_PROVIDER`, `GROQ_MODEL`,
  `GEMINI_MODEL`, `GEMINI_EMBED_MODEL`, `AWS_REGION`, `S3_BUCKET_NAME`) live
  in `overlays/kind/app.env` → a `ConfigMap` (`threadline-config`) that
  go-app loads wholesale via `envFrom`.
- **Secrets** (`SECRET`, `BOT_PASSWORD`, `AI_RESPONDER_PASSWORD`,
  `GROQ_API_KEY`, `GEMINI_API_KEY`, `POSTGRES_PASSWORD`, `RABBITMQ_USER`,
  `RABBITMQ_PASSWORD`) live in `overlays/kind/secrets.env` (git-ignored,
  you create it from `secrets.env.example`) → a `Secret`
  (`threadline-secrets`).
- Connection strings that depend on both (`DSN`, `AMQP_SERVER_URL`) and the
  ones that are just fixed Service DNS names (`REDIS_ADDRESS`,
  `WEAVIATE_BASE_URL`, `KAFKA_BROKERS`) are assembled directly in
  `k8s/base/go-app.yaml` using Kubernetes' `$(VAR)` env expansion, since
  they're determined by the cluster topology, not something you'd tune per
  environment.

## Run it

```sh
# 1. Create the cluster (1 control-plane + 2 workers)
kind create cluster --config k8s/kind-config.yaml

# 2. Build the two app images (same Dockerfiles as docker-compose)
docker build -f backend.dockerfile -t threadline/go-app:dev .
docker build -f frontend.dockerfile -t threadline/frontend:dev .

# 3. Load them into the kind cluster (kind nodes can't see your local
#    docker daemon's image cache otherwise)
kind load docker-image threadline/go-app:dev --name threadline
kind load docker-image threadline/frontend:dev --name threadline

# 4. Fill in your real secrets (never committed - see k8s/.gitignore)
cp k8s/overlays/kind/secrets.env.example k8s/overlays/kind/secrets.env
# edit k8s/overlays/kind/secrets.env with real values

# 5. Apply everything
kubectl apply -k k8s/overlays/kind

# 6. Watch it come up
kubectl -n threadline get pods -w

# 7. Reach it (Caddy is the single entrypoint, same as docker-compose)
kubectl -n threadline port-forward svc/caddy 8081:80
# then open http://localhost:8081
```

## Things to try

- **Self-healing**: `kubectl -n threadline delete pod <go-app-pod>` and
  watch the Deployment bring up a replacement.
- **Scaling**: `kubectl -n threadline scale deployment/go-app --replicas=2`
  (the websocket server doesn't share state across replicas, so this is
  more about observing k8s behavior than a real HA setup).
- **Rolling update**: `kubectl -n threadline set image deployment/go-app go-app=threadline/go-app:dev2`
  (after rebuilding/reloading a new tag), then
  `kubectl -n threadline rollout status deployment/go-app`, then
  `kubectl -n threadline rollout undo deployment/go-app` to roll back.
- **Inspect a pod**: `kubectl -n threadline describe pod <pod>` to read
  through events, probe results, and resource usage.
- **Drain a worker**: `kubectl drain <worker-node> --ignore-daemonsets --delete-emptydir-data`
  and watch pods reschedule onto the remaining nodes.

## Verified

All of the following have since been run end-to-end on a real `kind`
cluster (1 control-plane + 2 workers) and are confirmed working:

- Cluster creation, image build/load, and `kubectl apply -k k8s/overlays/kind`
  bringing up all 9 components healthy.
- Two-user chat end to end: register/login via `http://localhost:8081`,
  real-time delivery over WebSocket, and Kafka-backed persistence to
  Postgres (confirmed via go-app logs showing each message produced to
  `chat_topic`, consumed, and saved to the DB).
- **Postgres persistence**: deleting `postgres-0` and waiting for it to
  come back Ready preserves all chat history (PVC-backed).
- **RabbitMQ persistence gap (found, not yet fixed)**: `msgqueue.Publish`
  doesn't set `DeliveryMode: amqp.Persistent`, so a message queued for an
  offline user is lost if `rabbitmq-0` is deleted/restarted before they
  reconnect. Chat history is unaffected since it's served from Postgres,
  but the "live delivery to an offline user" queue is not actually durable.
- **Rolling update**: `kubectl set image deploy/go-app go-app=<new-tag>`
  completes with zero failed requests (verified via a concurrent curl
  loop against `/api/`), and `kubectl rollout undo` correctly restores the
  previous image.
- **RabbitMQ probe tuning**: the default 1s exec-probe timeout
  (`rabbitmq-diagnostics -q ping`) was too aggressive for a
  resource-constrained local cluster and caused a restart/crash-loop
  cascade into go-app (whose RabbitMQ reconnect logic exits fatally on a
  failed attempt). Fixed with a `startupProbe` and a longer liveness
  timeout in `k8s/base/rabbitmq.yaml`; the readiness probe still uses the
  default 1s timeout and may need the same treatment if it keeps flapping
  under load.

If something doesn't come up, start with
`kubectl -n threadline describe pod <pod>` and `kubectl -n threadline logs <pod>`.
