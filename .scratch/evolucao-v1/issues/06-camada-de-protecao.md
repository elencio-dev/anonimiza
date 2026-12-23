# 06: Camada de proteção para APIs de IA

**What to build:** Um cliente HTTP com a camada envia pedidos anonimizados e recebe respostas revertidas.

**Blocked by:** 03

**Status:** resolved

- [x] O servidor externo nunca recebe os valores detectados
- [x] Pedidos não inspecionáveis falham sem chegar ao servidor
- [x] Usuários que compartilham o cliente ficam isolados
- [x] A aplicação pode negar a reversão
- [x] Marcadores levemente alterados são revertidos
