# The prompt mark lives inside PROMPT so output without a trailing newline keeps its line.
# The invisible U+2060 lets axo cut zsh's end of line mark without guessing what it looks like.
PROMPT_EOL_MARK=$'\u2060'${PROMPT_EOL_MARK-'%B%S%#%s%b'}
_axo_precmd() {
  [[ $PROMPT == *'133;A'* ]] || PROMPT=$'%{\e]133;A\a%}'$PROMPT
}
_axo_preexec() {
  print -n '\e]133;C\a'
}
autoload -Uz add-zsh-hook
add-zsh-hook precmd _axo_precmd
add-zsh-hook preexec _axo_preexec
