# OPERAÇÃO - mcp-produto-pdv

## 🔧 Procedimentos Operacionais

### Startup
1. Verificar .env centralizado
2. Executar migrations
3. Iniciar serviços dependentes
4. Subir aplicação
5. Validar health checks

### Backup
- **Database**: Backup diário automático
- **Configurações**: Versionamento Git
- **Logs**: Retenção 30 dias

### Troubleshooting
```bash
# Logs da aplicação
kubectl logs -l app=mcp-produto-pdv -f

# Status dos pods
kubectl get pods,svc,ingress

# Métricas
curl http://localhost:8080/metrics
```

### Rollback
```bash
# Rollback para versão anterior
kubectl rollout undo deployment/mcp-produto-pdv

# Verificar status
kubectl rollout status deployment/mcp-produto-pdv
```

## 📞 Contatos

- **Equipe**: DevOps Team
- **Escalation**: SRE Team
- **Emergency**: On-call rotation

---
*Runbook operacional*