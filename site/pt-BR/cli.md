# Terminal

```sh
anonimiza arquivo.txt
anonimiza -context < entrada.txt > saida.txt
ANONIMIZA_KEY="$(cat chave.txt)" anonimiza -pseudonyms app.log
```

O texto vai para a saída padrão e as quantidades, para a saída de erros. O código de saída é 0 em caso de sucesso, 1 em caso de falha e 2 em caso de uso incorreto. O comando não reverte: a sessão termina com ele.
