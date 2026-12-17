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

## Not verified yet

This sandbox doesn't have `kind`, `kubectl`, or `kubeconform` installed, so
the following have **not** actually been run or tested, only written from
reading the existing `docker-compose.yml`/`Caddyfile`/`.env.example` and
reasoning about the app's behavior:

- Creating the kind cluster.
- Building/loading the images and `kubectl apply -k k8s/overlays/kind`.
- Whether every env var and probe actually gets the app healthy end to end
  (in particular: the Kafka `KAFKA_ADVERTISED_LISTENERS` value, and the
  `wait-for-dependencies` initContainer's hostnames/ports).
- Any of the "things to try" commands above.

What **was** verified: all YAML files parse (`yaml.safe_load_all`), and the
only actual Go code change (the two health endpoints) has passing unit
tests (`go test ./httpserver/...`) and a clean `go vet ./httpserver/...`.

If you install `kind`/`kubectl` and something doesn't come up, start with
`kubectl -n threadline describe pod <pod>` and `kubectl -n threadline logs <pod>`.
