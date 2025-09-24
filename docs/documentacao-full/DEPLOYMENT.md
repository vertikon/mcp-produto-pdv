# DEPLOYMENT - mcp-produto-pdv

## 🚀 Processo de Deploy

### Desenvolvimento Local
```bash
# 1. Subir dependências
docker-compose up -d postgres redis

# 2. Executar aplicação
make dev

# 3. Verificar health
curl http://localhost:8080/health
```

### Produção
```bash
# 1. Build da imagem
make build

# 2. Deploy Kubernetes
kubectl apply -f deployments/k8s/

# 3. Verificar pods
kubectl get pods -l app=mcp-produto-pdv
```

## 📦 Artefatos

- **Imagem Docker**: `vertikon/mcp-produto-pdv:latest`
- **Registry**: GitHub Container Registry
- **Manifests K8s**: `deployments/k8s/`

## 🔧 Configuração

### Variáveis de Ambiente
- `APP_ENV`: development/production
- `DB_HOST`: Host do PostgreSQL
- `REDIS_HOST`: Host do Redis
- `APP_PORT`: Porta da aplicação (8080)

---
*Deploy automatizado via GitHub Actions*
