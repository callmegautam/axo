## axo port

Show what is using a port, and stop it

```
axo port [number] [flags]
```

### Examples

```
  axo port              list listening ports
  axo port 3000         what is on 3000
  axo port 3000 --kill  stop it
```

### Options

```
      --dry-run   only say what would be stopped
  -h, --help      help for port
      --json      output JSON
      --kill      stop the process using the port
  -y, --yes       do not ask
```

### SEE ALSO

* [axo](axo.md)	 - Small tools for the terminal

