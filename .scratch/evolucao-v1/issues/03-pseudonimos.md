# 03: Pseudônimos com HMAC-SHA256

**What to build:** Com uma chave, o mesmo dado recebe o mesmo pseudônimo em qualquer sessão, na biblioteca e no comando.

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] Grafias diferentes do mesmo dado recebem o mesmo pseudônimo
- [ ] Chave com menos de 32 bytes é recusada e chave impressa não revela o segredo
- [ ] É possível não guardar os valores originais
- [ ] O comando lê a chave de variável de ambiente
