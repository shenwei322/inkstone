#!/usr/bin/env bash
# =============================================================================
# InkStone 一键安装脚本（Linux 服务器 / Docker Compose）
#
# 在克隆好的仓库里执行：
#   ./install.sh
#   ./install.sh --domain blog.example.com
#
# 全新服务器上直接管道执行（自动克隆仓库到 /opt/inkstone）：
#   curl -fsSL https://raw.githubusercontent.com/shenwei322/inkstone/main/install.sh \
#     | bash -s -- --domain blog.example.com
#
# 参数：
#   --domain <域名>    站点域名（推荐，走 Nginx + HTTPS 反代；如 blog.example.com）
#   --no-domain        无域名试用：直接 http://<服务器IP>:3000 访问
#   --dir <路径>       安装目录（管道执行时的克隆位置，默认 /opt/inkstone）
#   --images-tar <文件> 用离线镜像包安装（deploy/package-images.sh 打出的 tar，
#                       免构建秒级启动；注意前端 API 地址在打镜像时已烘焙固化）
#   --mirror <前缀>    git 克隆加速前缀（直连失败后自动尝试，默认 https://gh-proxy.com/）
#   --keep-env         已有 .env 时直接复用，不再询问
#   -y, --yes          全部使用默认值，不交互（管道执行请配合 --domain 或 --no-domain）
#   --dry-run          只打印将要执行的步骤与生成的 .env，不落盘不启动
#
# 重复执行 = 重新部署 / 升级（git pull 后再跑一遍即可）。
# 首个在站点上注册的账号自动成为管理员（空库首个用户授予 admin）。
# =============================================================================
set -euo pipefail

REPO_URL="https://github.com/shenwei322/inkstone.git"
COMPOSE_PROD="docker-compose.prod.yml"
COMPOSE_OFFLINE="docker-compose.offline.yml"
TRIAL_OVERRIDE="compose.trial.yml"
DEFAULT_INSTALL_DIR="/opt/inkstone"
HEALTH_WAIT_SECONDS=180

DOMAIN="" NO_DOMAIN=false KEEP_ENV=false ASSUME_YES=false DRY_RUN=false
INSTALL_DIR="" IMAGES_TAR="" MIRROR_PREFIX="https://gh-proxy.com/"

info() { printf '\033[36m[inkstone]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[警告]\033[0m %s\n' "$*"; }
err()  { printf '\033[31m[错误]\033[0m %s\n' "$*" >&2; }
die()  { err "$*"; exit 1; }

usage() { sed -n '2,26p' "$0" 2>/dev/null || grep -E '^#( |$)' "$0" | head -30; exit 0; }

confirm() { # confirm <提示语> —— 返回 0 = 是
  local reply
  [ "$ASSUME_YES" = true ] && return 0
  read -r -p "$1 [y/N]: " reply || return 1
  [[ "$reply" =~ ^[Yy] ]]
}

# ---------- 参数解析 ----------
while [ $# -gt 0 ]; do
  case "$1" in
    --domain)       DOMAIN="${2:-}"; shift 2 ;;
    --no-domain)    NO_DOMAIN=true; shift ;;
    --dir)          INSTALL_DIR="${2:-}"; shift 2 ;;
    --images-tar)   IMAGES_TAR="${2:-}"; shift 2 ;;
    --mirror)       MIRROR_PREFIX="${2:-}"; shift 2 ;;
    --keep-env)     KEEP_ENV=true; shift ;;
    -y|--yes)       ASSUME_YES=true; shift ;;
    --dry-run)      DRY_RUN=true; shift ;;
    -h|--help)      usage ;;
    *)              die "未知参数：$1（--help 查看用法）" ;;
  esac
done

if [ -n "$IMAGES_TAR" ] && [ ! -f "$IMAGES_TAR" ]; then
  die "镜像包不存在：$IMAGES_TAR"
fi

# ---------- 定位 / 克隆仓库 ----------
# 管道执行（curl | bash）时脚本本身不在仓库里，需要先克隆。
SELF_PATH="${BASH_SOURCE[0]:-}"
if [ -f "$SELF_PATH" ] && [ -f "$(dirname "$SELF_PATH")/$COMPOSE_PROD" ]; then
  APP_DIR="$(cd "$(dirname "$SELF_PATH")" && pwd)"
  IN_REPO=true
else
  IN_REPO=false
  APP_DIR="${INSTALL_DIR:-$DEFAULT_INSTALL_DIR}"
fi

need_git=false
if [ "$IN_REPO" = false ] && [ ! -f "$APP_DIR/$COMPOSE_PROD" ]; then
  need_git=true
fi

if [ "$DRY_RUN" != true ]; then
  command -v git >/dev/null 2>&1 || [ "$need_git" = false ] \
    || die "未找到 git，请先安装：apt install -y git"
fi

if [ "$need_git" = true ]; then
  if [ -e "$APP_DIR" ] && [ -n "$(ls -A "$APP_DIR" 2>/dev/null)" ]; then
    die "目录 $APP_DIR 已存在且非空，请换一个 --dir 或手动处理后再试"
  fi
  mkdir -p "$(dirname "$APP_DIR")"
  info "克隆仓库到 $APP_DIR（直连失败会自动走加速前缀）"
  if [ "$DRY_RUN" = true ]; then
    info "[dry-run] git clone $REPO_URL $APP_DIR"
    info "[dry-run] 未实际克隆，后续用脚本所在目录的文件继续预览"
    SKIP_DIR_CHECK=true
  elif git clone "$REPO_URL" "$APP_DIR" 2>/dev/null; then
    :
  else
    warn "直连 GitHub 克隆失败，改用加速前缀：$MIRROR_PREFIX"
    git clone "${MIRROR_PREFIX}${REPO_URL}" "$APP_DIR" \
      || die "克隆失败：请检查网络，或用 --mirror 指定可用的加速前缀"
  fi
fi
if [ "${SKIP_DIR_CHECK:-}" != true ]; then
  cd "$APP_DIR"
  [ -f "$COMPOSE_PROD" ] || die "$APP_DIR 下没有 $COMPOSE_PROD，不是完整的 InkStone 仓库"
fi

# ---------- Docker 预检 ----------
SUDO=""
if [ "$DRY_RUN" != true ]; then
  if [ "$(id -u)" -ne 0 ]; then
    command -v sudo >/dev/null 2>&1 || die "请用 root 运行，或安装 sudo 后以普通用户运行"
    SUDO="sudo"
  fi
  command -v docker >/dev/null 2>&1 \
    || die "未找到 Docker，请先安装：curl -fsSL https://get.docker.com | sh"
  $SUDO docker compose version >/dev/null 2>&1 \
    || die "未找到 docker compose v2 插件，请安装：apt install -y docker-compose-plugin"
  $SUDO docker info >/dev/null 2>&1 \
    || die "Docker 守护进程未运行：systemctl start docker"

  # 端口占用软检查（默认绑定 127.0.0.1:8080 / :3000，被占时 compose 会起不来）
  for port in 8080 3000; do
    if curl -fsS --max-time 2 "http://127.0.0.1:$port/" >/dev/null 2>&1; then
      warn "127.0.0.1:$port 已有服务在监听，部署可能因端口冲突失败"
    fi
  done
fi

# ---------- 密钥生成 ----------
rand_hex() { # rand_hex <字节数> —— 输出 2n 个十六进制字符
  if command -v openssl >/dev/null 2>&1; then openssl rand -hex "$1"
  else od -An -tx1 -N"$1" /dev/urandom | tr -d ' \n'; fi
}
rand_alnum() { # rand_alnum <长度> —— 纯字母数字（避免破坏 DSN）
  local out=""
  while [ ${#out} -lt "$1" ]; do
    out="${out}$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c "$(( $1 - ${#out} ))" || true)"
  done
  printf '%s' "$out"
}

DB_PASSWORD="$(rand_alnum 24)"
JWT_SECRET="$(rand_hex 32)"

# ---------- 域名 / 访问模式 ----------
if [ -n "$DOMAIN" ] && [ "$NO_DOMAIN" = true ]; then
  die "--domain 与 --no-domain 不能同时使用"
fi
if [ -z "$DOMAIN" ] && [ "$NO_DOMAIN" != true ] && [ "$ASSUME_YES" = true ]; then
  NO_DOMAIN=true   # 非交互且未指定域名：落到试用模式
fi
if [ -z "$DOMAIN" ] && [ "$NO_DOMAIN" != true ]; then
  if [ ! -t 0 ]; then
    die "管道执行请指定 --domain <域名> 或 --no-domain，或直接在终端里交互运行"
  fi
  printf '站点域名（用于 HTTPS 反代访问，如 blog.example.com；直接回车 = 无域名试用）: '
  read -r DOMAIN || DOMAIN=""
  [ -n "$DOMAIN" ] || NO_DOMAIN=true
fi

detect_ip() {
  local ip=""
  ip=$(curl -fsS --max-time 5 https://api.ipify.org 2>/dev/null || true)
  if [ -z "$ip" ]; then
    ip=$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src"){print $(i+1); exit}}')
  fi
  printf '%s' "$ip"
}

TRIAL_MODE=false
if [ "$NO_DOMAIN" = true ]; then
  TRIAL_MODE=true
  SERVER_IP="$(detect_ip)"
  [ -n "$SERVER_IP" ] || SERVER_IP="<服务器IP>"
  SITE_URL="http://${SERVER_IP}:3000"
  API_BASE="http://${SERVER_IP}:8080"
  FRONTEND_BIND_VAL="0.0.0.0"
  BACKEND_BIND_VAL="0.0.0.0"
else
  DOMAIN="${DOMAIN#https://}"; DOMAIN="${DOMAIN#http://}"; DOMAIN="${DOMAIN%/}"
  SITE_URL="https://$DOMAIN"
  API_BASE="$SITE_URL"
  FRONTEND_BIND_VAL="127.0.0.1"
  BACKEND_BIND_VAL="127.0.0.1"
fi

# ---------- 生成 .env ----------
ENV_FILE=".env"
env_content() {
  if [ "$TRIAL_MODE" = true ]; then
    cat <<EOF
# 由 install.sh 生成（无域名试用模式，$(date '+%F %T')）—— 完整可选项见 .env.example
APP_ENV=production
DB_USER=blog
DB_PASSWORD=$DB_PASSWORD
DB_NAME=blog_platform
JWT_SECRET=$JWT_SECRET
FRONTEND_URL=$SITE_URL
ADMIN_URL=$SITE_URL
PUBLIC_API_URL=$API_BASE
NEXT_PUBLIC_API_URL=$API_BASE/api/v1
NEXT_PUBLIC_SITE_URL=$SITE_URL
BACKEND_BIND=$BACKEND_BIND_VAL
FRONTEND_BIND=$FRONTEND_BIND_VAL
# 试用模式说明：APP_ENV=production 会话 Cookie 要求 HTTPS，http 直连会被浏览器
# 丢弃（登录后一刷新就掉线）。本脚本已附带 compose.trial.yml 把 APP_ENV 降为
# development 规避；将来挂上域名后删掉该文件并重跑 ./install.sh 即可。
EOF
  else
    cat <<EOF
# 由 install.sh 生成（$(date '+%F %T')）—— 完整可选项见 .env.example
APP_ENV=production
DB_USER=blog
DB_PASSWORD=$DB_PASSWORD
DB_NAME=blog_platform
JWT_SECRET=$JWT_SECRET
FRONTEND_URL=$SITE_URL
ADMIN_URL=$SITE_URL
PUBLIC_API_URL=$API_BASE
NEXT_PUBLIC_API_URL=$API_BASE/api/v1
NEXT_PUBLIC_SITE_URL=$SITE_URL
BACKEND_BIND=$BACKEND_BIND_VAL
FRONTEND_BIND=$FRONTEND_BIND_VAL
# 可信反代：反代部署在另一台机器（走公网连后端）时必须填它的地址，例如：
# TRUSTED_PROXIES=203.0.113.9/32
# TRUSTED_PROXIES=
UPDATE_ENABLED=true
EOF
  fi
}

if [ -f "$ENV_FILE" ]; then
  if [ "$KEEP_ENV" = true ] || confirm "已存在 $ENV_FILE，沿用现有配置？（重新生成会把旧的备份）"; then
    info "沿用现有 $ENV_FILE"
  else
    BACKUP="$ENV_FILE.bak.$(date '+%Y%m%d%H%M%S')"
    cp "$ENV_FILE" "$BACKUP"
    info "已备份旧配置到 $BACKUP，重新生成 $ENV_FILE"
    if [ "$DRY_RUN" = true ]; then env_content; else env_content >"$ENV_FILE"; chmod 600 "$ENV_FILE"; fi
  fi
else
  if [ "$DRY_RUN" = true ]; then
    info "[dry-run] 将写入 $ENV_FILE，内容如下："
    env_content
  else
    env_content >"$ENV_FILE"
    chmod 600 "$ENV_FILE"
    info "已生成 $ENV_FILE（含随机 DB_PASSWORD / JWT_SECRET，权限 600）"
  fi
fi

# ---------- 试用模式覆盖文件：http 下让登录可用 ----------
if [ "$TRIAL_MODE" = true ]; then
  trial_yaml="# 由 install.sh 生成：无域名 http 试用模式专用。
# APP_ENV 降为 development，会话 Cookie 才能不带 __Host- 前缀（该前缀要求
# HTTPS，http 下浏览器会静默丢弃，表现为登录后一刷新就掉线）。
# 挂上域名后：删除本文件，重跑 ./install.sh --domain <域名>。
services:
  backend:
    environment:
      APP_ENV: development
"
  if [ "$DRY_RUN" = true ]; then
    info "[dry-run] 将写入 $TRIAL_OVERRIDE"
  else
    printf '%s\n' "$trial_yaml" >"$TRIAL_OVERRIDE"
    info "已生成 $TRIAL_OVERRIDE（试用模式 Cookie 降级开关）"
  fi
fi

# ---------- 组装 compose 命令 ----------
COMPOSE_FILES=()
if [ -n "$IMAGES_TAR" ]; then
  [ -f "$IMAGES_TAR" ] || die "镜像包不存在：$IMAGES_TAR"
  [ -f "$COMPOSE_OFFLINE" ] || die "当前目录没有 $COMPOSE_OFFLINE，无法走离线镜像模式"
  COMPOSE_FILES=(-f "$COMPOSE_OFFLINE")
else
  COMPOSE_FILES=(-f "$COMPOSE_PROD")
fi
if [ "$TRIAL_MODE" = true ]; then COMPOSE_FILES+=(-f "$TRIAL_OVERRIDE"); fi

run_compose() {
  if [ "$DRY_RUN" = true ]; then
    info "[dry-run] $SUDO docker compose --env-file $ENV_FILE ${COMPOSE_FILES[*]} $*"
  else
    $SUDO docker compose --env-file "$ENV_FILE" "${COMPOSE_FILES[@]}" "$@"
  fi
}

# ---------- 执行安装 ----------
if [ -n "$IMAGES_TAR" ]; then
  warn "离线镜像模式：前端 API 地址（NEXT_PUBLIC_API_URL）在打包时已烘焙进镜像，"
  warn "若与本次 .env 里的域名不一致，前端将连不上后端（需按当前域名重新打包）"
  if [ "$DRY_RUN" = true ]; then
    info "[dry-run] $SUDO docker load -i $IMAGES_TAR"
  else
    info "导入镜像包 $IMAGES_TAR …"
    $SUDO docker load -i "$IMAGES_TAR" || die "docker load 失败：镜像包可能已损坏"
  fi
  run_compose up -d --wait
else
  info "构建并启动（首次需拉取基础镜像并编译前后端，耗时数分钟）…"
  run_compose up -d --build --wait
fi

# ---------- 健康检查 ----------
if [ "$DRY_RUN" != true ]; then
  info "等待后端就绪（最多 ${HEALTH_WAIT_SECONDS}s）…"
  waited=0
  until curl -fsS --max-time 3 "http://127.0.0.1:8080/healthz" >/dev/null 2>&1; do
    waited=$((waited + 3))
    if [ "$waited" -ge "$HEALTH_WAIT_SECONDS" ]; then
      err "后端在 ${HEALTH_WAIT_SECONDS}s 内未通过健康检查"
      err "排查：$SUDO docker compose --env-file $ENV_FILE ${COMPOSE_FILES[*]} logs backend"
      exit 1
    fi
    sleep 3
  done
fi

# ---------- 收尾提示 ----------
if [ "$TRIAL_MODE" = true ]; then
  cat <<EOF

============================================================
 InkStone 已启动（无域名试用模式）
------------------------------------------------------------
 站点地址   : $SITE_URL
 管理后台   : $SITE_URL/admin
 数据库密码 / JWT 密钥 : 保存在 $APP_DIR/$ENV_FILE
------------------------------------------------------------
 * 第一个注册的账号自动成为管理员
 * 试用模式登录依赖 $TRIAL_OVERRIDE（http Cookie 降级）
 * 正式使用：准备域名 + HTTPS 反代后重跑
   ./install.sh --domain <你的域名>
============================================================
EOF
else
  cat <<EOF

============================================================
 InkStone 已启动
------------------------------------------------------------
 站点地址   : $SITE_URL
 管理后台   : $SITE_URL/admin
 配置文件   : $APP_DIR/$ENV_FILE（含数据库密码与 JWT 密钥，权限 600）
------------------------------------------------------------
 * 第一个注册的账号自动成为管理员
 * 还差最后一步 —— Nginx + HTTPS 反代（前后端默认只监听 127.0.0.1）：
     1. 参考配置：deploy/nginx/inkstone.conf（注意 sitemap.xml / robots.txt /
        feed.xml 三处必须精确匹配转发后端，否则 SEO 接口 404）
     2. 证书：certbot --nginx -d $DOMAIN
 * 常用命令（在 $APP_DIR 下）：
     查看日志 : $SUDO docker compose --env-file $ENV_FILE ${COMPOSE_FILES[*]} logs -f
     停止     : $SUDO docker compose --env-file $ENV_FILE ${COMPOSE_FILES[*]} down
     升级     : git pull && ./install.sh --keep-env
============================================================
EOF
fi
