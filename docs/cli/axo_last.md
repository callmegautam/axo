## axo last

Copy the previous command's output

```
axo last [count] [flags]
```

### Examples

```
  axo last          copy the previous output
  axo last 3        the last three, with their commands
  axo last -c --md  with the command, in a code fence
  axo last --pick   choose from recent commands
```

### Options

```
  -c, --command   include the command
  -h, --help      help for last
      --md        wrap in a code fence
      --pick      choose from recent commands
      --print     print instead of copying
      --raw       do not hide tokens, keys and passwords
```

### SEE ALSO

* [axo](axo.md)	 - Small tools for the terminal

