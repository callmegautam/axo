export AXO_HOOK=bash
_axo_precmd() {
  printf '\u2060\e[7m%%\e[0m%*s\r\e[K' "$((${COLUMNS:-80} - 1))" ''
  [[ $PS1 == *'133;A'* ]] || PS1='\[\e]133;A\a\]'$PS1$'\[\u2064\]'
}
_axo_preexec() {
  printf '\e]133;C\a'
  [[ -z $AXO_LOG ]] || printf '\e]7773;%s\a' "$(HISTTIMEFORMAT= history 1 | sed 's/^ *[0-9]*[* ] *//' | base64 | tr -d '\n')"
}
PS0='$(_axo_preexec)'
PROMPT_COMMAND="${PROMPT_COMMAND:+$PROMPT_COMMAND$'\n'}_axo_precmd"
