# Marcadores e pseudônimos fazem parte do contrato público

Os marcadores saem do programa: ficam em logs, bancos de dados e conversas. Mudar a forma como são escritos ou calculados separaria, sem aviso, registros da mesma pessoa. Por isso, conta como mudança incompatível, assim como remover uma função.

O contrato cobre a API exportada, os valores dos tipos, o formato dos marcadores e o cálculo dos pseudônimos: os primeiros 8 bytes, em hexadecimal maiúsculo, do HMAC-SHA256 de `TIPO:valor normalizado`. Testes comparam cada tipo com códigos calculados pelo `openssl`, para que uma refatoração ou uma nova versão do Go não os mude sem que ninguém perceba.

Até a v1.0.0, mudanças incompatíveis só vêm em uma nova versão secundária (v0.X.0) e aparecem nas notas da release. A partir da v1.0.0, só em uma nova versão principal. O que a detecção encontra não faz parte do contrato: pode melhorar em qualquer versão.
