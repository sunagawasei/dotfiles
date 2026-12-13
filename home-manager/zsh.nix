{ config, lib, pkgs, ... }:
let
  colors = import ./colors.nix;
in
{
  programs.zsh = {
    enable = true;
    dotDir = "${config.xdg.configHome}/zsh";

    defaultKeymap = "emacs";

    # ---- 履歴 ----
    history = {
      size = 50000;
      save = 50000;
      path = "${config.home.homeDirectory}/.config/zsh/.zsh_history";
      extended = true;       # EXTENDED_HISTORY
      ignoreAllDups = true;  # hist_ignore_all_dups
      findNoDups = true;     # hist_find_no_dups
      ignoreSpace = true;    # hist_ignore_space
      saveNoDups = true;     # hist_save_no_dups
      share = true;          # share_history
    };

    # HM に対応 option がない setopt
    setOptions = [
      "HIST_VERIFY"
      "HIST_REDUCE_BLANKS"
      "HIST_NO_STORE"
      "HIST_EXPAND"
      "NO_BG_NICE"      # unsetopt bg_nice
      "LIST_PACKED"
      "NO_BEEP"
      "NO_LIST_TYPES"   # unsetopt list_types
      # dotディレクトリ/dotfileを補完候補にも含める（fzf-tab等の補完はこのオプションでglob展開する）
      "GLOB_DOTS"
    ];

    # ---- エイリアス ----
    shellAliases = {
      vtmp = ''nvim "''${TMPDIR%/}/$(date "+%Y%m%d_%H%M%S").md"'';
      ssh = ''TERM=xterm-256color \ssh'';
      # 適用はdarwin-apply(packages.nix)に一本化。hostnameもflake refもそちらが持つ
      nupdate = "nix flake update --flake ~/.config && darwin-apply";
      nupdate-cursor = "nix flake update nixpkgs-cursor --flake ~/.config && darwin-apply";
      nupdate-gh = "nix flake update nixpkgs-gh --flake ~/.config && darwin-apply";
    };

    # Zinit の zsh-completions が compinit より前にロードされるため
    # HM の自動 compinit を抑制し、initContent 内で手動制御
    completionInit = "";

    # ---- .zshenv (envExtra) ----
    # HM が自動で ZDOTDIR export と hm-session-vars.sh の source を追加するため
    # それらはここに含めない
    envExtra = ''
      # 人間判定: TTY かつ AI エージェントの環境変数が無いときだけ人間。
      # [[ -o interactive ]] や $TERM は AI のシェルでも真になるため使えない。
      is_human() {
        [[ -t 0 && -t 1 ]] || return 1
        [[ -z $CLAUDECODE$CODEX_SANDBOX$GEMINI_CLI$CURSOR_AGENT$AI_AGENT ]]
      }

      # Homebrew (最初に評価 — 他のツールが依存)
      # AI は PATH だけ要る。shellenv と gh の呼び出しで起動が約0.25秒延びるため人間だけが評価する
      if is_human; then
        [ -x /opt/homebrew/bin/brew ] && eval "$(/opt/homebrew/bin/brew shellenv)"

        # Homebrew GitHub API token (cycloud-io/tap に必要)
        # --hostname 明示でローカルキーリングから直接読む（ネットワークアクセスなし）
        if command -v gh &>/dev/null; then
          HOMEBREW_GITHUB_API_TOKEN=$(gh auth token --hostname github.com 2>/dev/null) && export HOMEBREW_GITHUB_API_TOKEN
        fi
      else
        export PATH="/opt/homebrew/bin:/opt/homebrew/sbin:$PATH"
      fi

      # Nix Home Manager（brew shellenv / path_helper より後に評価して優先させる）
      # useUserPackages=true の home.packages は ~/.nix-profile でなく /etc/profiles/per-user に入る
      for p in "$HOME/.nix-profile/bin" "/etc/profiles/per-user/$USER/bin"; do
        [ -d "$p" ] && export PATH="$p:$PATH"
      done

      # Docker認証ヘルパー
      export PATH=$PATH:${config.home.homeDirectory}/.config/cycloud/bin

      # Go バイナリパス (ガード付き)
      if command -v go &>/dev/null; then
        export PATH="$PATH:$(go env GOPATH)/bin"
      fi

      # mysql-client (keg-only)
      export PATH="/opt/homebrew/opt/mysql-client/bin:$PATH"

      # Rust
      [ -f "$HOME/.cargo/env" ] && . "$HOME/.cargo/env"

      # claude CLI は CLAUDE_CODE_SSE_PORT に一致する lock を優先して選ぶ。
      # cwd 照合による取り違えは nvim 側(utils/claudecode_port.lua)で塞ぐ。
      if [ -n "$HERDR_WORKSPACE_ID" ]; then
        export CLAUDE_CODE_SSE_PORT=$(( 10000 + $(printf '%s' "$HERDR_WORKSPACE_ID" | cksum | cut -d' ' -f1) % 39152 ))
      fi

      # 人間にも AI にも届く設定(my.env)
      [ -f ~/.config/zsh/env.zsh ] && source ~/.config/zsh/env.zsh

      if ! is_human; then
        # 答える人がいないので、エディタ・ページャ・認証プロンプトは待たずに即返す
        export EDITOR=true VISUAL=true GIT_EDITOR=true GIT_SEQUENCE_EDITOR=true
        export PAGER=cat GIT_PAGER=cat MANPAGER=cat
        export GIT_TERMINAL_PROMPT=0
        # AI だけに届く設定(my.ai)
        [ -f ~/.config/zsh/ai.zsh ] && source ~/.config/zsh/ai.zsh
      fi
    '';

    # ---- .zprofile (profileExtra) ----
    profileExtra = ''
      # path_helper (/etc/zprofile) 後に Nix を再度先頭に置く
      for p in "$HOME/.nix-profile/bin" "/etc/profiles/per-user/$USER/bin"; do
        [ -d "$p" ] && export PATH="$p:$PATH"
      done
    '';

    # ---- .zshrc (initContent) ----
    # initExtra/initExtraFirst は deprecated → initContent + lib.mkOrder を使用
    initContent = lib.mkMerge [
      (lib.mkOrder 500 ''
        # /etc/zshrc(nix-darwin)が .zprofile の後に brew shellenv で brew を先頭へ戻すため、Nix を再度先頭に置く
        for p in "$HOME/.nix-profile/bin" "/etc/profiles/per-user/$USER/bin"; do
          [ -d "$p" ] && export PATH="$p:$PATH"
        done
        # Ctrl+Z の誤入力によるジョブの一時停止は AI の端末でも防ぐ。
        [[ -t 0 ]] && stty susp undef

        # AI のシェルは素の zsh のまま使う。エイリアス・プラグイン・プロンプトは人間だけ
        is_human || return 0

        # 人間だけに届く設定(my.human)
        [ -f ~/.config/zsh/human.zsh ] && source ~/.config/zsh/human.zsh

        # コアダンプファイルを作成しない
        limit coredumpsize 0
        # flow control無効化（Ctrl+S/Ctrl+Qによる端末停止を防止、zeno ^x^sに必要）
        stty -ixon
      '')
      (lib.mkOrder 1000 ''
        # ---- プラグインマネージャー (Zinit) ----
        ZINIT_HOME="''${XDG_DATA_HOME:-''${HOME}/.local/share}/zinit/zinit.git"
        if [ ! -d "$ZINIT_HOME" ]; then
          mkdir -p "$(dirname $ZINIT_HOME)"
          git clone https://github.com/zdharma-continuum/zinit.git "$ZINIT_HOME"
        fi
        source "$ZINIT_HOME/zinit.zsh"

        # ---- 補完初期化ヘルパー（turbo wait"0b" の atinit から呼ばれる）----
        __setup_completions() {
          zicompinit
          zicdreplay
          # zoxide（compdef が compinit 後に正常動作）
          if [[ "$CLAUDECODE" != "1" ]]; then
            eval "$(zoxide init --cmd cd zsh)"
          fi
          # bashcompinit + 外部ツール補完
          autoload -U +X bashcompinit && bashcompinit
          complete -C "$(command -v aws_completer)" aws
          complete -o nospace -C "$(command -v terraform)" terraform
          # Google Cloud SDK 補完
          if command -v gcloud &>/dev/null; then
            _gcloud_bin="$(command -v gcloud)"
            _gcloud_root="$(dirname "$(readlink -f "$_gcloud_bin")")/.."
            for f in completion.zsh.inc; do
              [[ -f "$_gcloud_root/google-cloud-sdk/$f" ]] && source "$_gcloud_root/google-cloud-sdk/$f" && continue
              [[ -f "$_gcloud_root/$f" ]] && source "$_gcloud_root/$f"
            done
            unset _gcloud_bin _gcloud_root
          fi
        }

        # ---- Pure プロンプト ----
        # 環境変数（読み込み前に設定が必要）
        PURE_CMD_MAX_EXEC_TIME=5
        PURE_GIT_PULL=0
        PURE_GIT_UNTRACKED_DIRTY=1
        PURE_GIT_DELAY_DIRTY_CHECK=1800
        PURE_PROMPT_SYMBOL="❯"
        PURE_PROMPT_VICMD_SYMBOL="❮"
        PURE_GIT_DOWN_ARROW="⇣"
        PURE_GIT_UP_ARROW="⇡"
        PURE_GIT_STASH_SYMBOL="≡"
        PURE_SUSPENDED_JOBS_SYMBOL="✦"

        # zstyle動作設定
        zstyle ':prompt:pure:git:stash' show yes
        zstyle ':prompt:pure:git:fetch' only_upstream yes
        zstyle ':prompt:pure:environment:nix-shell' show yes

        # zstyleカラー設定（Ghost Visor）
        # MAIN: foregrounds.main
        zstyle ':prompt:pure:path' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:git:arrow' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:git:action' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:prompt:success' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:git:branch' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:git:stash' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:suspended_jobs' color '${colors.foregrounds.main}'

        # TERTIARY: blues_slates.comment_gray
        zstyle ':prompt:pure:git:branch:cached' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:git:dirty' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:execution_time' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:prompt:continuation' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:virtualenv' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:host' color '${colors.blues_slates.comment_gray}'
        zstyle ':prompt:pure:user' color '${colors.blues_slates.comment_gray}'

        # ERROR: ❯ は常に統一色。rootログイン時のみ警告色
        zstyle ':prompt:pure:prompt:error' color '${colors.foregrounds.main}'
        zstyle ':prompt:pure:user:root' color '${colors.ansi.red}'

        zinit ice compile'(pure|async).zsh' pick'async.zsh' src'pure.zsh'
        zinit light sindresorhus/pure

        # ---- WezTerm OSC 7 対応 ----
        # WezTermに現在のディレクトリを通知（タブタイトル表示用）
        if [ "$TERM_PROGRAM" = "WezTerm" ] || [ -n "$WEZTERM_PANE" ]; then
          __wezterm_osc7() {
            printf '\e]7;file://%s%s\e\\' "$HOST" "$PWD"
          }
          # シェルidle/busy状態の通知（pane閉じ確認制御用）
          __wezterm_set_user_var() {
            printf '\033]1337;SetUserVar=%s=%s\007' "$1" "$(printf '%s' "$2" | base64)"
          }
          __wezterm_preexec() { __wezterm_set_user_var WEZTERM_BUSY 1; }
          __wezterm_precmd_busy() { __wezterm_set_user_var WEZTERM_BUSY 0; }
          # Claude Code 終了後にpaneタイトル(OSC 2)へ残る状態グリフを消去する。
          # プロンプト復帰時のみ発火する(claude動作中はzshがブロックされ発火しない)ため、
          # claude終了直後にタブがcwd表示へ戻り、状態インジケータの残留を防ぐ。
          __wezterm_reset_title() { printf '\e]2;\e\\'; }
          autoload -Uz add-zsh-hook
          add-zsh-hook precmd __wezterm_osc7
          add-zsh-hook preexec __wezterm_preexec
          add-zsh-hook precmd  __wezterm_precmd_busy
          add-zsh-hook precmd  __wezterm_reset_title
        fi

        # ---- Kube current context (Pure preprompt セグメント / psvar[21]) ----
        # kubectl を呼ばず KUBECONFIG が指す kubeconfig の current-context を直接パースし、
        # Pure 1行目の git 情報塊の直後（exec_time の前）へ表示する。
        # KUBECONFIG が設定済みでも、Kubernetes の作業ディレクトリでのみ表示する。
        # ディレクトリとファイルの判定には外部コマンドを使わず、config 変化時だけ awk で再パースする。
        zmodload zsh/stat 2>/dev/null
        typeset -g __kube_ctx_sig="" __kube_ctx=""

        # Pure の PROMPT へ psvar[21] セグメントを1度だけ差し込む（マーカー %(19V の直前）。
        # 冪等＆Pure 再 setup 対策として precmd 先頭でも再確認する。glob を避けた split-rejoin 方式。
        __kube_prompt_patch() {
          [[ $PROMPT == *'%21v'* ]] && return     # 既にパッチ済み
          [[ $PROMPT == *'%(19V'* ]] || return    # マーカー無し（Pure 仕様変更等）は no-op
          local seg='%(21V. %F{${colors.teals.mid_bright}}⎈ %21v%f.)'
          local pre="''${PROMPT%%'%(19V'*}"
          local suf="''${PROMPT#*'%(19V'}"
          PROMPT="''${pre}''${seg}%(19V''${suf}"
        }

        __kube_prompt_directory() {
          local dir=$PWD
          local -a configs
          while [[ "$dir" != / && "$dir" != "$HOME" ]]; do
            [[ -f "$dir/.kube-prompt" || -f "$dir/Chart.yaml" ||
               -f "$dir/kustomization.yaml" || -f "$dir/kustomization.yml" ||
               -f "$dir/Kustomization" ]] && return 0
            configs=( "$dir"/.kubeconfig{,.*}(N-.) )
            (( $#configs )) && return 0
            # 別の Git リポジトリや worktree の目印を引き継がない。
            [[ -e "$dir/.git" ]] && break
            dir="''${dir:h}"
          done
          return 1
        }

        # current-context を mtime+size signature キャッシュ付きでパース（変化時のみ再パース）。
        __kube_ctx_update() {
          local -a files=( "''${(@s.:.)KUBECONFIG}" )

          local sig="" f
          typeset -A st
          for f in $files; do
            [[ -n "$f" && -r "$f" ]] || continue
            zstat -H st "$f" 2>/dev/null && sig+="$f:$st[mtime]:$st[size];"
          done

          [[ "$sig" == "$__kube_ctx_sig" ]] && return
          __kube_ctx_sig="$sig"

          local ctx=""
          for f in $files; do
            [[ -n "$f" && -r "$f" ]] || continue
            ctx=$(awk -F'current-context:[[:space:]]*' '/^current-context:/{print $2; exit}' "$f")
            [[ -n "$ctx" ]] && break
          done
          __kube_ctx="$ctx"
        }

        __kube_precmd() {
          __kube_prompt_patch
          if [[ -z "$KUBECONFIG" ]] || ! __kube_prompt_directory; then
            psvar[21]=
            return
          fi
          __kube_ctx_update
          # @ より前で短縮。psvar は %v 描画時に % を再解釈しないためエスケープ不要。
          [[ -n "$__kube_ctx" ]] && psvar[21]="''${__kube_ctx%%@*}" || psvar[21]=
        }
        autoload -Uz add-zsh-hook
        __kube_prompt_patch
        add-zsh-hook precmd __kube_precmd

        # ---- キーバインド ----
        bindkey '^p' history-search-backward
        bindkey '^n' history-search-forward

        autoload -Uz edit-command-line
        zle -N edit-command-line
        bindkey '^x^e' edit-command-line

        # zsh-autosuggestions 部分適用
        bindkey '^[f' forward-word
        bindkey '^[[C' forward-char

        # 1文字ずつ受諾（Ctrl+F）— デフォルトの forward-char(全受諾) より細かい粒度
        partial-accept-char() { zle .forward-char }
        zle -N partial-accept-char
        bindkey '^f' partial-accept-char

        # 非英数字（/・空白・.・-等）を区切りに受諾（Ctrl+O）
        partial-accept-subword() {
          local WORDCHARS=""
          zle .forward-word
        }
        zle -N partial-accept-subword
        bindkey '^o' partial-accept-subword

        # 補完用
        bindkey '^y' accept-and-menu-complete
        bindkey '^]' accept-and-hold

        # ---- 補完機能 ----
        # BEGIN GENERATED COLORS: ZSH COMPLETION
        # LS_COLORS overrides eza/theme.yml, so discard inherited values in interactive shells.
        # Non-interactive shells do not read this block; scripts invoking eza must unset LS_COLORS themselves.
        unset LS_COLORS
        typeset -ga ZSH_COMPLETION_COLORS=(
          'fi=38;2;205;233;245'
          'di=38;2;183;154;208'
          'ln=38;2;198;155;246'
          'pi=38;2;146;191;217'
          'bd=38;2;171;164;196'
          'cd=38;2;171;164;196'
          'so=38;2;146;191;217'
          'ex=38;2;118;214;196'
          '*.png=38;2;208;212;240'
          '*.jpg=38;2;208;212;240'
          '*.svg=38;2;208;212;240'
          '*.mp4=38;2;183;154;208'
          '*.mkv=38;2;183;154;208'
          '*.mp3=38;2;205;115;201'
          '*.ogg=38;2;205;115;201'
          '*.flac=38;2;205;115;201'
          '*.wav=38;2;205;115;201'
          '*.age=38;2;223;190;144'
          '*.pem=38;2;223;190;144'
          '*.pdf=38;2;190;184;216'
          '*.key=38;2;190;184;216'
          '*.zip=38;2;226;131;154'
          '*.gz=38;2;226;131;154'
          '*.tar=38;2;226;131;154'
          '*.tar.gz=38;2;226;131;154'
          '*.tmp=38;2;158;151;184'
          '*.bak=38;2;158;151;184'
          '*.so=38;2;171;164;196'
          '*.o=38;2;171;164;196'
          '*.ninja=38;2;146;191;217'
          '*.go=38;2;175;184;217'
          '*.rs=38;2;175;184;217'
          '*.py=38;2;175;184;217'
          '*.ts=38;2;175;184;217'
          '*.lua=38;2;175;184;217'
          '*.js=38;2;175;184;217'
          'or=38;2;226;131;154'
        )
        # END GENERATED COLORS: ZSH COMPLETION
        # FZF カラー設定
        export FZF_DEFAULT_OPTS='
          --color=bg+:${colors.core.selection_bg},bg:-1,fg:${colors.foregrounds.main},fg+:${colors.core.selection_fg}
          --color=hl:${colors.teals.bright},hl+:${colors.core.selection_fg},info:${colors.blues_slates.comment_gray},marker:${colors.core.selection_fg}
          --color=prompt:${colors.ui.accent_fg},spinner:${colors.ui.accent_fg},pointer:${colors.core.selection_fg},header:${colors.blues_slates.comment_gray}
          --color=border:${colors.teals.border},gutter:-1
        '

        # fzf キーバインド: Ctrl+T (ファイル選択), Alt+C (ディレクトリ移動), Ctrl+R (履歴検索)
        # Ctrl+R は fzf-history-widget が担当(HISTFILE=矢印キーと同一ソース)。zeno は ^R を奪わない
        [[ -f "${pkgs.fzf}/share/fzf/key-bindings.zsh" ]] && source "${pkgs.fzf}/share/fzf/key-bindings.zsh"

        # Worklog CLI completion
        fpath=(${config.home.homeDirectory}/.local/share/zsh/site-functions $fpath)

        # fzf-tab・補完スタイル設定（compinit前に宣言しても有効）
        zstyle ':completion:*' menu no
        zstyle ':fzf-tab:complete:cd:*' disabled-on any  # zoxideとの競合を回避
        zstyle ':completion:*' matcher-list 'm:{a-z}={A-Z}'
        zstyle ':completion:*' list-colors "''${ZSH_COMPLETION_COLORS[@]}"
        zstyle ':completion:*' completer _complete _match

        # ---- Google Cloud SDK (PATH設定のみ同期) ----
        if command -v gcloud &>/dev/null; then
          _gcloud_bin="$(command -v gcloud)"
          _gcloud_root="$(dirname "$(readlink -f "$_gcloud_bin")")/.."
          for f in path.zsh.inc; do
            [[ -f "$_gcloud_root/google-cloud-sdk/$f" ]] && source "$_gcloud_root/google-cloud-sdk/$f" && continue
            [[ -f "$_gcloud_root/$f" ]] && source "$_gcloud_root/$f"
          done
          unset _gcloud_bin _gcloud_root
        fi

        # ---- Turbo mode zinit ----
        # wait"0a": fpath追加（compinit前）
        zinit ice wait"0a" lucid blockf atpull'zinit creinstall -q .'
        zinit light zsh-users/zsh-completions

        zinit ice wait"0a" lucid as"completion"
        zinit snippet https://raw.githubusercontent.com/msysh/aws-cdk-zsh-completion/main/_cdk

        # wait"0b": compinit実行 → fzf-tab
        zinit ice wait"0b" lucid atinit'__setup_completions'
        zinit light Aloxaf/fzf-tab

        # wait"0c": zeno（fzf-tab の後）
        zinit ice wait"0c" lucid \
          atload'
          __zeno_space_wrapper() {
            local orig_buffer="$BUFFER"
            zle zeno-auto-snippet
            if [[ "$BUFFER" == "$orig_buffer" ]]; then
              LBUFFER+=" "
            fi
          }
          zle -N __zeno_space_wrapper
          bindkey " " __zeno_space_wrapper
          bindkey "^m" zeno-auto-snippet-and-accept-line
          # Ctrl+R は zeno の smart-history(別SQLite DB・書き込み停止済み)ではなく
          # fzf-history-widget(HISTFILE=矢印キーと同一ソース)を使う
          bindkey "^x^s" zeno-insert-snippet
        '
        zinit light yuki-yano/zeno.zsh

        # wait"0d": syntax-highlighting（autosuggestions より先に読み込む）
        zinit ice wait"0d" lucid atload'
          typeset -A ZSH_HIGHLIGHT_STYLES
          ZSH_HIGHLIGHT_STYLES[default]="fg=${colors.zsh.default}"
          ZSH_HIGHLIGHT_STYLES[arg0]="fg=${colors.zsh.default}"
          ZSH_HIGHLIGHT_STYLES[command]="fg=${colors.zsh.command},bold"
          ZSH_HIGHLIGHT_STYLES[builtin]="fg=${colors.zsh.command},bold"
          ZSH_HIGHLIGHT_STYLES[alias]="fg=${colors.zsh.command},bold"
          ZSH_HIGHLIGHT_STYLES[function]="fg=${colors.zsh.command},bold"
          ZSH_HIGHLIGHT_STYLES[unknown-token]="fg=${colors.semantic.error},bold"
          ZSH_HIGHLIGHT_STYLES[path]="fg=${colors.zsh.path},underline"
          ZSH_HIGHLIGHT_STYLES[single-quoted-argument]="fg=${colors.zsh.string}"
          ZSH_HIGHLIGHT_STYLES[double-quoted-argument]="fg=${colors.zsh.string}"
          ZSH_HIGHLIGHT_STYLES[single-hyphen-option]="fg=${colors.zsh.option}"
          ZSH_HIGHLIGHT_STYLES[double-hyphen-option]="fg=${colors.zsh.option}"
          ZSH_HIGHLIGHT_STYLES[comment]="fg=${colors.zsh.comment}"
        '
        zinit light zsh-users/zsh-syntax-highlighting

        # autosuggestions: 同期ロード（turbo だと初回プロンプトで widget がバインドされない）
        zinit ice lucid atload'
          # hexは小文字必須: zsh 5.9はregion_highlightを読み戻し時に小文字へ正規化し、
          # autosuggestionsのhighlight_resetは完全一致でエントリを除去するため、
          # 大文字だと右矢印受け入れ後もグレーが残る (zsh-autosuggestions#698と同根)
          ZSH_AUTOSUGGEST_HIGHLIGHT_STYLE="fg=${lib.toLower colors.zsh.comment}"
          ZSH_AUTOSUGGEST_PARTIAL_ACCEPT_WIDGETS+=(forward-word partial-accept-char partial-accept-subword)
        '
        zinit light zsh-users/zsh-autosuggestions

        # ---- ローカル設定 ----
        if [ -f ~/.zshrc.local ]; then source ~/.zshrc.local; fi
      '')
    ];
  };
}
