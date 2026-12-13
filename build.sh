set -e
appName="openlist"
builtAt="$(date +'%F %T %z')"
gitAuthor="The OpenList Projects Contributors <noreply@oplist.org>"
gitCommit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown)

# Frontend releases are published to this fixed GitHub repository.
frontendRepo="yeqing-me/OpenList-Frontend"

fetch_release() {
  local auth=()
  if [ -n "${GITHUB_TOKEN:-}" ]; then
    auth=(-H "Authorization: Bearer $GITHUB_TOKEN")
  fi
  curl -fsSL --retry 3 --max-time 60 "${auth[@]}" "https://api.github.com/repos/$frontendRepo/releases$1"
}

version=${GITHUB_REF_NAME:-$(git describe --abbrev=0 --tags --match 'v*' 2>/dev/null || echo v0.0.0)}
webVersion=local
if [[ "$1" == dev || "$1" == beta || "$1" == release ]]; then
  if [[ "$1" != release || "$version" == dev-* || "$version" == beta-* ]]; then
    version=${GITHUB_REF_NAME:-$1}
    release_json=$(fetch_release '' | jq -c '[.[] | select(.tag_name | startswith("edge-"))][0] // empty')
  fi
  if [[ -z "${release_json:-}" ]]; then
    release_json=$(fetch_release /latest)
  fi
  webVersion=$(jq -er '.tag_name' <<< "$release_json")
fi

echo "backend version: $version"
echo "frontend version: $webVersion"

ldflags="\
-w -s \
-X 'github.com/yeqing-me/OpenList/v4/internal/conf.BuiltAt=$builtAt' \
-X 'github.com/yeqing-me/OpenList/v4/internal/conf.GitAuthor=$gitAuthor' \
-X 'github.com/yeqing-me/OpenList/v4/internal/conf.GitCommit=$gitCommit' \
-X 'github.com/yeqing-me/OpenList/v4/internal/conf.Version=$version' \
-X 'github.com/yeqing-me/OpenList/v4/internal/conf.WebVersion=$webVersion' \
"

# Keep sqlite driver tag selection centralized to avoid target drift.
GetBuildTagsForTarget() {
  local target="$1"
  case "$target" in
    linux-loong64|linux-mips|linux-mips64|linux-mips64le|linux-mipsle)
      echo "jsoniter,sqlite_cgo_compat"
      ;;
    *)
      echo "jsoniter"
      ;;
  esac
}

GetMuslStaticLdflags() {
  echo "-linkmode external -extldflags '-static -fpic' $ldflags"
}

# Fail fast if a musl build artifact is not fully static.
AssertStaticBinary() {
  local binary="$1"
  if [ ! -f "$binary" ]; then
    echo "Error: binary not found: $binary"
    return 1
  fi

  if command -v readelf >/dev/null 2>&1; then
    if readelf -l "$binary" 2>/dev/null | grep -q "Requesting program interpreter"; then
      echo "Error: binary is not fully static: $binary"
      readelf -l "$binary" | grep "Requesting program interpreter" || true
      return 1
    fi
    return 0
  fi

  if command -v file >/dev/null 2>&1; then
    if file "$binary" | grep -qi "dynamically linked"; then
      echo "Error: binary is dynamically linked: $binary"
      file "$binary"
      return 1
    fi
    return 0
  fi

  echo "Warning: readelf/file not found, skip static verification for $binary"
  return 0
}

# Select the standard (non-lite) frontend dist tarball from a release asset list.
# Released frontend versions still publish both `openlist-frontend-dist-<ver>.tar.gz`
# and `openlist-frontend-dist-lite-<ver>.tar.gz`, so match the standard name exactly
# instead of relying on the lite artifact being absent. Exactly one match is required:
# a silent mismatch would hand a multi-line or empty string to curl.
ResolveFrontendDistURL() {
  local assets="$1"
  local releaseName="$2"
  local url
  local count

  url=$(printf '%s\n' "$assets" | grep -E "openlist-frontend-dist-v[0-9][^/]*\.tar\.gz$" || true)
  count=$(printf '%s\n' "$url" | grep -c . || true)
  if [ "$count" -ne 1 ]; then
    echo "Error: expected exactly 1 standard frontend dist tarball in $releaseName, got $count" >&2
    if [ "$count" -gt 0 ]; then
      printf '%s\n' "$url" >&2
    fi
    return 1
  fi

  printf '%s\n' "$url"
}

FetchWebRelease() {
  local assets url
  assets=$(jq -r '.assets[].browser_download_url' <<< "$release_json")
  url=$(ResolveFrontendDistURL "$assets" "$webVersion")
  curl -fsSL --retry 3 "$url" -o dist.tar.gz
  rm -rf public/dist && mkdir -p public/dist
  tar -xzf dist.tar.gz -C public/dist
  rm -f dist.tar.gz
  test -s public/dist/index.html
}

BuildTarget() {
  local ext=""
  case "$GOOS-$GOARCH" in
    windows-amd64|windows-arm64) ext=.exe ;;
    linux-amd64|linux-arm64) ;;
    *) echo "Unsupported target: $GOOS-$GOARCH" >&2; return 1 ;;
  esac
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" go build -trimpath -tags=jsoniter \
    -o "build/$appName-$GOOS-$GOARCH$ext" -ldflags="$ldflags" .
}

BuildDocker() {
  go build -o ./bin/"$appName" -ldflags="$ldflags" -tags=jsoniter .
}

PrepareBuildDockerMusl() {
  mkdir -p build/musl-libs
  BASE="https://github.com/OpenListTeam/musl-compilers/releases/latest/download/"
  FILES=(x86_64-linux-musl-cross aarch64-linux-musl-cross)
  for i in "${FILES[@]}"; do
    url="${BASE}${i}.tgz"
    lib_tgz="build/${i}.tgz"
    curl -fsSL -o "${lib_tgz}" "${url}"
    tar xf "${lib_tgz}" --strip-components 1 -C build/musl-libs
    rm -f "${lib_tgz}"
  done
}

BuildDockerMultiplatform() {
  go mod download

  # run PrepareBuildDockerMusl before build
  export PATH=$PATH:$PWD/build/musl-libs/bin

  docker_lflags="$(GetMuslStaticLdflags)"
  export CGO_ENABLED=1

  OS_ARCHES=(linux-amd64 linux-arm64)
  CGO_ARGS=(x86_64-linux-musl-gcc aarch64-linux-musl-gcc)
  for i in "${!OS_ARCHES[@]}"; do
    os_arch=${OS_ARCHES[$i]}
    cgo_cc=${CGO_ARGS[$i]}
    os=${os_arch%%-*}
    arch=${os_arch##*-}
    build_tags=$(GetBuildTagsForTarget "$os_arch")
    export GOOS=$os
    export GOARCH=$arch
    export CC=${cgo_cc}
    echo "building for $os_arch"
    CGO_LDFLAGS="-static" go build -o build/$os/$arch/"$appName" -ldflags="$docker_lflags" -tags="$build_tags" .
    AssertStaticBinary "build/$os/$arch/$appName"
  done
}

case "$1" in
  dev|beta|release)
    FetchWebRelease
    case "$2" in
      docker) BuildDocker ;;
      docker-multiplatform) BuildDockerMultiplatform ;;
      web) ;;
      target) BuildTarget ;;
      "")
        for GOOS in linux windows; do
          for GOARCH in amd64 arm64; do
            BuildTarget
          done
        done ;;
      *) echo "Unknown target: $2" >&2; exit 1 ;;
    esac ;;
  prepare) PrepareBuildDockerMusl ;;
  *) echo "Usage: bash build.sh {dev|beta|release|prepare} [docker|docker-multiplatform|web|target]" >&2; exit 1 ;;
esac
