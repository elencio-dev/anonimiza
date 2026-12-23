# Command line

```sh
anonimiza file.txt
anonimiza -context < input.txt > output.txt
ANONIMIZA_KEY="$(cat key.txt)" anonimiza -pseudonyms app.log
```

Text goes to standard output and the counts to standard error. The exit code is 0 on success, 1 on failure and 2 on incorrect usage. Without `-context`, it also says that names and other kinds were not looked for.

The text must be in UTF-8. In another encoding, such as those of old Windows files, detection may miss most of the data: the command warns, but still writes the text and exits with 0. `-version` shows the version.

The command does not restore: the session ends with it.
