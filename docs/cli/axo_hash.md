## axo hash

Checksum a file or pipe, and verify a download

```
axo hash [file] [flags]
```

### Examples

```
  axo hash app.tar.gz
  axo hash app.tar.gz --verify 9f86d08...
```

### Options

```
  -a, --algorithm string   md5, sha1, sha256 or sha512 (default "sha256")
  -h, --help               help for hash
      --verify string      checksum to compare with
```

### SEE ALSO

* [axo](axo.md)	 - Small tools for the terminal

