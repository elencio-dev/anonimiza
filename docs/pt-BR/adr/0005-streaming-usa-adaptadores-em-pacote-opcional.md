# Streaming usa adaptadores, em um pacote opcional

A camada protege pedidos e respostas completas de qualquer API baseada em JSON sem conhecer o provedor. Uma resposta em streaming é diferente: um marcador pode vir dividido entre dois eventos, e só sabendo onde cada provedor põe o texto dá para juntar os pedaços.

Esse conhecimento fica em funções pequenas, os adaptadores, no pacote `providers`. A aplicação os escolhe em `Transport.Adapters`, e o `protect` não os importa. Um provedor novo exige uma função, e não uma mudança na camada, e quem não usa streaming não carrega nada a mais.

Sem adaptadores, as respostas em streaming chegam com os marcadores. Preferimos isso a adivinhar: em um evento que nenhum adaptador reconhece, cada texto é revertido separadamente, o que é seguro, mas não junta marcadores divididos.

O mesmo pacote tem um cliente mínimo para os serviços mais conhecidos. Ele não pretende substituir as bibliotecas oficiais, que funcionam com a camada pelo cliente HTTP ou pelo endereço base.
