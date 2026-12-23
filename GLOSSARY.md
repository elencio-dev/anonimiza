# Anonimiza

Proteção de textos em português que contêm dados pessoais brasileiros, antes que saiam do controle de quem os detém.

## Language

**Dado pessoal**:
Um trecho do texto que identifica ou ajuda a identificar alguém.
_Avoid_: informação sensível, PII

**Tipo**:
A categoria de um dado pessoal, como CPF, e-mail ou nome.
_Avoid_: classe, entidade

**Achado**:
Um trecho que a detecção decidiu tratar como dado pessoal.
_Avoid_: match, ocorrência

**Marcador**:
O texto entre colchetes que ocupa o lugar de um dado pessoal.
_Avoid_: token, placeholder, máscara

**Marcador numerado**:
Marcador que só tem significado dentro da sessão que o criou.

**Pseudônimo**:
Marcador que é sempre o mesmo para o mesmo dado pessoal e a mesma chave, em qualquer sessão.
_Avoid_: hash

**Chave**:
O segredo de que dependem os pseudônimos. Quem a tem consegue descobrir dados de formato curto, como CPF, por tentativa.

**Sessão**:
A relação entre marcadores e valores originais de uma conversa ou de um usuário.
_Avoid_: contexto, cofre

**Reverter**:
Trocar marcadores pelos valores originais que a sessão conhece.
_Avoid_: desanonimizar, descriptografar

**Descartar**:
Fazer a sessão esquecer os valores originais. Marcadores já emitidos deixam de ser reversíveis.

**Detecção por formato**:
Reconhecimento de dados que têm forma própria e, em geral, dígito verificador.

**Detecção por contexto**:
Reconhecimento de dados sem forma própria a partir das palavras ao redor. É uma heurística: erra mais que a detecção por formato.

**Camada de proteção**:
O ponto entre a aplicação e um serviço externo em que os pedidos são anonimizados e as respostas, revertidas.
_Avoid_: proxy, gateway
