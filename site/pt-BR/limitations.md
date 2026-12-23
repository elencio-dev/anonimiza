# Limitações e LGPD

- **Por padrão, não detecta nomes, endereços, RG, datas de nascimento nem cartões.** Com `WithContextDetection`, detecta parte deles.
- Mesmo com contexto, não detecta nomes em minúsculas, prenomes isolados, nomes incomuns sem uma palavra que os anuncie nem cidades soltas.
- Não detecta nomes com acentos em forma de escape (`Jo\u00e3o`) em texto comum. Em JSON, a camada os decodifica.
- Não detecta dados bancários, de saúde ou outros dados sensíveis.
- Não detecta dados por extenso ("arroba", "cinco dois nove") nem dígitos separados um a um.
- Não detecta telefone fixo sem DDD, fixo de dez dígitos sem formatação nem celular sem DDD e sem hífen.
- Sem chave, o mesmo CPF com e sem máscara recebe marcadores diferentes, para que a reversão devolva o texto exato.
- A sessão guarda os valores originais em memória. Quem tem a sessão consegue reverter os dados. `Discard` libera essa memória, mas não a sobrescreve.

## Responsabilidades e LGPD

O resultado é uma pseudonimização, não uma anonimização: há reversão, e o restante do texto ainda pode identificar alguém. Usar a biblioteca não garante, sozinha, conformidade com a LGPD. Cabe a quem a integra:

- avaliar o acerto da detecção com textos reais do próprio caso;
- isolar sessões, proteger a chave e definir quem pode reverter;
- decidir se o que não é detectado pode ser enviado ao serviço externo.
