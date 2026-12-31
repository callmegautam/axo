export AXO_HOOK=zsh
# Invisible characters let axo cut zsh's end of line mark and find where the command starts.
PROMPT_EOL_MARK=$'\u2060'${PROMPT_EOL_MARK-'%B%S%#%s%b'}
_axo_precmd() {
  [[ $PROMPT == *'133;A'* ]] && return
  PROMPT=$'%{\e]133;A\a%}'$PROMPT$'%{\u2064%}'
  [[ -z $RPROMPT ]] || RPROMPT=$'%{\u2064%}'$RPROMPT
}
_axo_preexec() {
  print -n '\e]133;C\a'
  [[ -z $AXO_LOG ]] || printf '\e]7773;%s\a' "$(print -rn -- "$1" | base64 | tr -d '\n')"
}
autoload -Uz add-zsh-hook
add-zsh-hook precmd _axo_precmd
add-zsh-hook preexec _axo_preexec
