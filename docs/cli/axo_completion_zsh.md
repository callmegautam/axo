## axo completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(axo completion zsh)

To load completions for every new session, execute once:

#### Linux:

	axo completion zsh > "${fpath[1]}/_axo"

#### macOS:

	axo completion zsh > $(brew --prefix)/share/zsh/site-functions/_axo

You will need to start a new shell for this setup to take effect.


```
axo completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### SEE ALSO

* [axo completion](axo_completion.md)	 - Generate the autocompletion script for the specified shell

