# 03: Pseudônimos com HMAC-SHA256

**What to build:** Com uma chave, o mesmo dado recebe o mesmo pseudônimo em qualquer sessão, na biblioteca e no comando.

**Blocked by:** 02

**Status:** resolved

- [x] Grafias diferentes do mesmo dado recebem o mesmo pseudônimo
- [x] Chave com menos de 32 bytes é recusada e chave impressa não revela o segredo
- [x] É possível não guardar os valores originais
- [x] O comando lê a chave de variável de ambiente
