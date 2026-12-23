# Command line

```sh
anonimiza file.txt
anonimiza -context < input.txt > output.txt
ANONIMIZA_KEY="$(cat key.txt)" anonimiza -pseudonyms app.log
```

Text goes to standard output and the counts to standard error. The exit code is 0 on success, 1 on failure and 2 on incorrect usage. The command does not restore: the session ends with it.
