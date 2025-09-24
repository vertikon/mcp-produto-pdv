# SEGURANÇA - mcp-produto-pdv

## 🔐 Medidas de Segurança

### Autenticação
- JWT Bearer Tokens
- Refresh Token rotation
- Session timeout: 24h

### Autorização
- RBAC (Role-Based Access Control)
- Políticas OPA (Open Policy Agent)
- Princípio do menor privilégio

### Proteção de Dados
- Criptografia TLS 1.3
- Dados sensíveis em vault
- .env centralizado protegido
- Logs sem informações sensíveis

### Container Security
- Imagens Alpine (minimal surface)
- Non-root user
- Security scanning (Trivy)
- Network policies

## 🛡️ Compliance

- LGPD compliance
- Audit logs completos
- Data retention policies
- Incident response plan

---
*Security by design*