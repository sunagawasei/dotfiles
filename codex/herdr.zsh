if [[ -o interactive ]]; then
  function codex {
    local arg
    for arg in "$@"; do
      case "$arg" in
        --) break ;;
        --no-daemon|--remote|--remote=*|remote-control|app-server)
          command codex "$@"
          return $?
          ;;
      esac
    done
    command codex --no-daemon "$@"
  }
fi
