# Limitações e LGPD

- **Por padrão, não detecta nomes, endereços, RG, datas de nascimento, cartões nem os outros tipos que dependem de contexto.** Com `WithContextDetection`, detecta parte deles.
- Mesmo com contexto, não detecta nomes incomuns sem uma palavra que os anuncie nem cidades soltas. Nomes em minúsculas só são detectados se forem comuns, e prenomes sozinhos em minúsculas também precisam de uma palavra como "com" ou "tia" antes, ou do que a pessoa fez, como em "juliana me ligou". Prenomes que também são palavras ou lugares, como Clara e Vitória, precisam de outro nome ou de algo que só se diz de pessoas, como em "falei com a Clara".
- Não detecta nomes com acentos em forma de escape (`Jo\u00e3o`) em texto comum. Em JSON, a camada os decodifica.
- Documentos como PIS, CNH, placas e contas bancárias só são detectados depois de uma palavra que os anuncie.
- Não detecta dados de saúde nem outras informações sensíveis, como religião ou opinião política.
- Não lê [arquivos, imagens nem áudio](decisions/0007.md). Extraia o texto antes.
- Não detecta dados por extenso ("arroba", "cinco dois nove") nem dígitos separados um a um.
- Sem uma palavra como "tel" antes, não detecta telefone fixo sem DDD, fixo de dez dígitos sem formatação nem celular sem DDD e sem hífen.
- Em tabelas como CSV, o título da coluna não ajuda a detecção: um nome ou RG sozinho em uma célula muitas vezes passa.
- Não procura dentro do que já está escrito como um pseudônimo, como `[CPF_A52998224725BCDE]`.
- Sem chave, o mesmo CPF com e sem máscara recebe marcadores diferentes, para que a reversão devolva o texto exato.
- A sessão guarda os valores originais em memória. Quem tem a sessão consegue reverter os dados. `Discard` sobrescreve os valores guardados, mas não os textos que a aplicação recebeu ou entregou.

## Responsabilidades e LGPD

O resultado é uma pseudonimização, não uma anonimização: há reversão, e o restante do texto ainda pode identificar alguém. Usar a biblioteca não garante, sozinha, conformidade com a LGPD. Cabe a quem a integra:

- avaliar o acerto da detecção com textos reais do próprio caso;
- isolar sessões, proteger a chave e definir quem pode reverter;
- decidir se o que não é detectado pode ser enviado ao serviço externo.

O que dizem as fontes, verificadas em 23 de dezembro de 2026 (isto não é orientação jurídica):

- O dado só deixa de ser pessoal se a anonimização não puder ser revertida com meios próprios ou esforços razoáveis ([LGPD, art. 12](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2018/lei/l13709.htm)).
- Em um estudo **preliminar**, a ANPD diz que as informações pseudonimizadas continuam sendo dados pessoais, e cita a pseudonimização entre as formas de reduzir riscos ([página 21](https://www.gov.br/anpd/pt-br/assuntos/regulacao/agenda-regulatoria-1/cp-estudo-preliminar_anonimizacao_e_pseudon.pdf/@@display-file/file)). O tema ainda estava em andamento na [agenda regulatória](https://www.gov.br/anpd/pt-br/assuntos/regulacao/agenda-regulatoria-1).
