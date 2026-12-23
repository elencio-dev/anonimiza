# Pseudônimo usa o valor normalizado e 64 bits

Com uma chave, `529.982.247-25` e `52998224725` recebem o mesmo pseudônimo, pois o objetivo é correlacionar registros. O custo é que a reversão devolve a primeira grafia vista na sessão, e não necessariamente a de cada ocorrência. Sem chave, o marcador numerado continua distinguindo as grafias e a reversão continua exata.

O pseudônimo leva 16 dígitos hexadecimais (64 bits) do HMAC-SHA256, e não os 6 do exemplo da proposta: com 24 bits, metade das bases com cerca de 5 mil pessoas teria duas delas com o mesmo pseudônimo. Pontuação, caixa, acentos e o formato das datas são igualados; abreviações, não. Mudar esse tamanho ou a normalização muda todos os pseudônimos já gravados.

Colisões não são tratadas: com 1 milhão de valores distintos do mesmo tipo, a chance de haver uma é de cerca de 3 em 100 milhões.
