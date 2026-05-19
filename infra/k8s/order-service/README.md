# Kubernetes manifests (Order Service)

Applies a minimal baseline for `service-order`:
- ConfigMap (env)
- Deployment (resources, liveness/readiness)
- Service (ClusterIP for HTTP; optionally add gRPC as needed)

Apply:
```bash
kubectl apply -f infra/k8s/order-service/
```

