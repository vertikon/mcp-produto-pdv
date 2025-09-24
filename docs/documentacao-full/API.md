# API - mcp-produto-pdv

## 📋 Visão Geral

API REST desenvolvida em Go para o sistema mcp-produto-pdv, com foco em operações de PDV e gestão de produtos.

## 🌐 Endpoints Principais

### Health Checks
- **GET** `/health` - Status geral do serviço
- **GET** `/health/ready` - Readiness probe
- **GET** `/health/live` - Liveness probe

### API v1
- **GET** `/api/v1/status` - Status da aplicação
- **POST** `/api/v1/products` - Criar produto
- **GET** `/api/v1/products` - Listar produtos
- **PUT** `/api/v1/products/{id}` - Atualizar produto

## 🔧 Configuração

Base URL: `http://localhost:8080`
Formato: JSON
Autenticação: JWT Bearer Token

## 📚 Documentação Técnica

- OpenAPI: `/api/openapi.yaml`
- Swagger UI: `http://localhost:8080/swagger`

---
*Documentação gerada automaticamente pelo sistema MCP*