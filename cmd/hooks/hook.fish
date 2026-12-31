set -gx AXO_HOOK fish
functions -q _axo_original_prompt; or functions -c fish_prompt _axo_original_prompt
function fish_prompt
    printf '\e]133;A\a'
    _axo_original_prompt
    printf '\u2064'
end
function _axo_preexec --on-event fish_preexec
    printf '\e]133;C\a'
    test -z "$AXO_LOG"; or printf '\e]7773;%s\a' (printf '%s' "$argv[1]" | base64 | string join '')
end
