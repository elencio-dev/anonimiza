# Terminal

```sh
anonimiza arquivo.txt
anonimiza -context < entrada.txt > saida.txt
ANONIMIZA_KEY="$(cat chave.txt)" anonimiza -pseudonyms app.log
```

O texto vai para a saída padrão e as quantidades, para a saída de erros. O código de saída é 0 em caso de sucesso, 1 em caso de falha e 2 em caso de uso incorreto. Sem `-context`, ele também diz que nomes e outros tipos não foram procurados.

`-version` mostra a versão.

O comando não reverte: a sessão termina com ele.

## Textos que não estão em UTF-8

Em outra codificação, como a de arquivos antigos do Windows, a detecção deixaria passar a maior parte dos dados. O comando não escreve nada e termina com 1. Converta o texto antes, escolhendo a codificação em que ele está:

```sh
iconv -f WINDOWS-1252 -t UTF-8 antigo.txt > novo.txt    # Linux e macOS
iconv -f UTF-16 -t UTF-8 antigo.txt > novo.txt
```

```powershell
# Windows, PowerShell 7
Get-Content antigo.txt -Encoding 1252 | Set-Content novo.txt -Encoding utf8
```

No PowerShell, use `unicode` no lugar de `1252` para UTF-16. Um texto com bytes zero também é recusado, porque UTF-16 fica assim. Se o seu não for UTF-16, remova-os: `tr -d '\000' < antigo.txt > novo.txt`.
