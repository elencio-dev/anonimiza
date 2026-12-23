# A camada de proteção recusa o que não consegue inspecionar

A camada é um `http.RoundTripper`, e não um cliente por provedor, para servir a qualquer API de IA baseada em JSON. Um pedido cujo corpo ela não sabe ler (upload, corpo comprimido, JSON inválido, outra codificação) falha em vez de seguir sem proteção.

Sem uma sessão no contexto do pedido, cada pedido usa uma sessão própria. Um `http.Client` costuma ser compartilhado entre usuários, e uma sessão única permitiria que a resposta de um trouxesse dados de outro.

Pelo mesmo motivo, chaves e números do JSON também são protegidos, embora um número trocado vire texto e possa ser recusado pelo serviço: um erro visível é melhor que um vazamento silencioso.

A exceção são dados binários em Base64 dentro do JSON, como imagens e assinaturas de raciocínio, enviados sem alteração. A detecção não consegue lê-los, e trechos aleatórios parecidos com um CNPJ corrompiam cerca de 3% das imagens de 200 KB. Um valor só é tratado assim em um endereço `data:`, em um campo conhecido ou a partir de 1.024 caracteres.
