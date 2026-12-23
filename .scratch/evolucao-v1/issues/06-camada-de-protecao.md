# 06: Camada de proteção para APIs de IA

**What to build:** Um cliente HTTP com a camada envia pedidos anonimizados e recebe respostas revertidas.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] O servidor externo nunca recebe os valores detectados
- [ ] Pedidos não inspecionáveis falham sem chegar ao servidor
- [ ] Usuários que compartilham o cliente ficam isolados
- [ ] A aplicação pode negar a reversão
- [ ] Marcadores levemente alterados são revertidos
