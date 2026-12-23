# Command line

```sh
anonimiza file.txt
anonimiza -context < input.txt > output.txt
ANONIMIZA_KEY="$(cat key.txt)" anonimiza -pseudonyms app.log
```

Text goes to standard output and the counts to standard error. The exit code is 0 on success, 1 on failure and 2 on incorrect usage. Without `-context`, it also says that names and other kinds were not looked for.

`-version` shows the version.

The command does not restore: the session ends with it.

## Text that is not in UTF-8

In another encoding, such as those of old Windows files, detection would miss most of the data. The command writes nothing and exits with 1. Convert the text first, choosing the encoding it is in:

```sh
iconv -f WINDOWS-1252 -t UTF-8 old.txt > new.txt    # Linux and macOS
iconv -f UTF-16 -t UTF-8 old.txt > new.txt
```

```powershell
# Windows, PowerShell 7
Get-Content old.txt -Encoding 1252 | Set-Content new.txt -Encoding utf8
```

In PowerShell, use `unicode` in place of `1252` for UTF-16. A text with zero bytes is refused too, because UTF-16 looks like that. If yours is not UTF-16, remove them: `tr -d '\000' < old.txt > new.txt`.
