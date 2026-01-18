# Visitors App - Basic Deployment

## Architecture

```mermaid
graph TB
    subgraph "External"
        Browser[Browser]
    end
    
    subgraph "OpenShift Cluster"
        subgraph "visitors-demo namespace"
            Route[Route<br/>visitors-frontend<br/>HTTPS edge termination]
            
            subgraph "Frontend Pod"
                Nginx[nginx<br/>port 3000]
                React[React Static Files]
            end
            
            subgraph "Backend Pod"
                Django[Django REST API<br/>port 8000]
            end
            
            subgraph "Database Pod"
                MySQL[(MySQL 5.7<br/>port 3306)]
            end
            
            FrontendSvc[Service<br/>visitors-frontend-service<br/>:3000]
            BackendSvc[Service<br/>visitors-backend-service<br/>:8000]
            MySQLSvc[Service<br/>mysql-service<br/>:3306]
            
            Secret[Secret<br/>mysql-auth]
        end
    end
    
    Browser -->|HTTPS| Route
    Route -->|HTTP| FrontendSvc
    FrontendSvc --> Nginx
    Nginx -->|serves| React
    Nginx -->|/api/* proxy| BackendSvc
    BackendSvc --> Django
    Django --> MySQLSvc
    MySQLSvc --> MySQL
    
    Secret -.->|credentials| Django
    Secret -.->|credentials| MySQL
```

## Prerequisites

- OpenShift cluster access
- `oc` and `kubectl` CLI tools
- `podman` for building images
- Docker Hub account

## Quick Start

### 1. Build and Push Frontend Image

```bash
podman login docker.io -u bod108
cd visitors-webui
podman build -t docker.io/bod108/visitors-webui:2.0.0 .
podman push docker.io/bod108/visitors-webui:2.0.0
```

### 2. Deploy to OpenShift

```bash
# Login to cluster
oc login <YOUR_CLUSTER_API_URL> --token=<YOUR_TOKEN>

# Create namespace
oc new-project visitors-demo

# Deploy all components
cd chapters/ch05
kubectl apply -f database.yaml
kubectl rollout status deployment mysql
kubectl apply -f backend.yaml
kubectl rollout status deployment visitors-backend
kubectl apply -f frontend.yaml
kubectl rollout status deployment visitors-frontend

# Create HTTPS route
oc create route edge visitors-frontend --service=visitors-frontend-service --port=3000

# Get the URL
echo "https://$(oc get route visitors-frontend -o jsonpath='{.spec.host}')"
```

### 3. Verify Deployment

```bash
kubectl get pods
kubectl get services
oc get routes
```

## Components

| Component | Image | Port | Description |
|-----------|-------|------|-------------|
| Frontend | `docker.io/bod108/visitors-webui:2.0.0` | 3000 | nginx serving React app, proxies /api to backend |
| Backend | `jdob/visitors-service:1.0.0` | 8000 | Django REST API |
| Database | `mysql:5.7` | 3306 | MySQL database |

## Key Features

- **No CORS issues**: Frontend nginx proxies API requests to backend internally
- **Backend not exposed**: Only frontend has an external route
- **HTTPS**: Edge TLS termination on the route
- **OpenShift compatible**: Runs as non-root user

## Troubleshooting

```bash
# Check pod logs
kubectl logs deployment/visitors-frontend
kubectl logs deployment/visitors-backend
kubectl logs deployment/mysql

# Check pod status
kubectl describe pod -l app=visitors
```
