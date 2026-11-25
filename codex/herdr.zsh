if [[ -o interactive && ${HERDR_ENV:-} == 1 && -n ${HERDR_WORKSPACE_ID:-} ]]; then
  function codex {
    if (( $# == 0 )); then
      command codex --no-daemon
    elif [[ $1 == resume || $1 == fork ]]; then
      command codex --no-daemon "$@"
    else
      command codex "$@"
    fi
  }
fi
