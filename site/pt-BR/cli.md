# Terminal

```sh
anonimiza arquivo.txt
anonimiza -context < entrada.txt > saida.txt
ANONIMIZA_KEY="$(cat chave.txt)" anonimiza -pseudonyms app.log
```

O texto vai para a saída padrão e as quantidades, para a saída de erros. O código de saída é 0 em caso de sucesso, 1 em caso de falha e 2 em caso de uso incorreto. Sem `-context`, ele também diz que nomes e outros tipos não foram procurados.

O texto precisa estar em UTF-8. Em outra codificação, como a de arquivos antigos do Windows, a detecção pode deixar passar a maior parte dos dados: o comando avisa, mas ainda escreve o texto e termina com 0. `-version` mostra a versão.

O comando não reverte: a sessão termina com ele.
