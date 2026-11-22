set -e
appName="openlist"
builtAt="$(date +'%F %T %z')"
gitAuthor="The OpenList Projects Contributors <noreply@oplist.org>"
gitCommit=$(git log --pretty=format:"%h" -1)

# Frontend releases are published to this fixed GitHub repository.
frontendRepo="yeqing-dist/OpenList-Frontend"

githubAuthArgs=""
if [ -n "$GITHUB_TOKEN" ]; then
  githubAuthArgs="--header \"Authorization: Bearer $GITHUB_TOKEN\""
fi

if [ "$1" = "dev" ]; then
  version="dev"
  webVersion="rolling"
elif [ "$1" = "beta" ]; then
  version="beta"
  webVersion="rolling"
else
  git tag -d beta || true
  # Always true if there's no tag
  version=$(git describe --abbrev=0 --tags 2>/dev/null || echo "v0.0.0")
  webVersion=$(eval "curl -fsSL --max-time 2 $githubAuthArgs \"https://api.github.com/repos/$frontendRepo/releases/latest\"" | grep "tag_name" | head -n 1 | awk -F ":" '{print $2}' | sed 's/\"//g;s/,//g;s/ //g')
fi

echo "backend version: $version"
echo "frontend version: $webVersion"

ldflags="\
-w -s \
-X 'git.ovh.im/yeqing/OpenList/v4/internal/conf.BuiltAt=$builtAt' \
-X 'git.ovh.im/yeqing/OpenList/v4/internal/conf.GitAuthor=$gitAuthor' \
-X 'git.ovh.im/yeqing/OpenList/v4/internal/conf.GitCommit=$gitCommit' \
-X 'git.ovh.im/yeqing/OpenList/v4/internal/conf.Version=$version' \
-X 'git.ovh.im/yeqing/OpenList/v4/internal/conf.WebVersion=$webVersion' \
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

FetchWebRolling() {
  pre_release_json=$(eval "curl -fsSL --max-time 2 $githubAuthArgs -H \"Accept: application/vnd.github.v3+json\" \"https://api.github.com/repos/$frontendRepo/releases/tags/edge\"")
  pre_release_assets=$(echo "$pre_release_json" | jq -r '.assets[].browser_download_url')

  pre_release_tar_url=$(ResolveFrontendDistURL "$pre_release_assets" "edge")

  curl -fsSL "$pre_release_tar_url" -o dist.tar.gz
  rm -rf public/dist && mkdir -p public/dist
  tar -zxvf dist.tar.gz -C public/dist
  rm -rf dist.tar.gz
}

FetchWebRelease() {
  release_json=$(eval "curl -fsSL --max-time 2 $githubAuthArgs -H \"Accept: application/vnd.github.v3+json\" \"https://api.github.com/repos/$frontendRepo/releases/latest\"")
  release_assets=$(echo "$release_json" | jq -r '.assets[].browser_download_url')
  release_tar_url=$(ResolveFrontendDistURL "$release_assets" "${webVersion:-latest}")
  
  curl -fsSL "$release_tar_url" -o dist.tar.gz
  rm -rf public/dist && mkdir -p public/dist
  tar -zxvf dist.tar.gz -C public/dist
  rm -rf dist.tar.gz
}

BuildLinux() {
  for arch in amd64 arm64; do
    echo "building for linux-${arch}"
    export GOOS=linux
    export GOARCH=${arch}
    export CGO_ENABLED=0
    go build -o "./build/$appName-linux-${arch}" -ldflags="$ldflags" -tags=jsoniter .
  done
}

BuildWindows() {
  for arch in amd64 arm64; do
    echo "building for windows-${arch}"
    export GOOS=windows
    export GOARCH=${arch}
    export CGO_ENABLED=0
    go build -o "./build/$appName-windows-${arch}.exe" -ldflags="$ldflags" -tags=jsoniter .
  done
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

BuildRelease() {
  mkdir -p "build"
  BuildLinux
  BuildWindows
}

MakeRelease() {
  cd build
  if [ -d compress ]; then
    rm -rv compress
  fi
  mkdir compress

  for i in $(find . -type f -name "$appName-linux-*"); do
    cp "$i" "$appName"
    tar -czvf compress/"$i".tar.gz "$appName"
    rm -f "$appName"
  done
  for i in $(find . -type f -name "$appName-windows-*"); do
    cp "$i" "$appName".exe
    zip compress/$(echo $i | sed 's/\.[^.]*$//').zip "$appName".exe
    rm -f "$appName".exe
  done
  cd compress

  find . -type f -print0 | xargs -0 md5sum >"$1"
  cat "$1"
  cd ../..
}

buildType=""
dockerType=""
otherParam=""

for arg in "$@"; do
  case $arg in
    dev|beta|release|zip|prepare)
      if [ -z "$buildType" ]; then
        buildType="$arg"
      fi
      ;;
    docker|docker-multiplatform|web)
      if [ -z "$dockerType" ]; then
        dockerType="$arg"
      fi
      ;;
    *)
      if [ -z "$otherParam" ]; then
        otherParam="$arg"
      fi
      ;;
  esac
done

if [ "$buildType" = "dev" ]; then
  FetchWebRolling
  if [ "$dockerType" = "docker" ]; then
    BuildDocker
  elif [ "$dockerType" = "docker-multiplatform" ]; then
    BuildDockerMultiplatform
  elif [ "$dockerType" = "web" ]; then
    echo "web only"
  else
    echo "Parameter error: dev builds require docker, docker-multiplatform or web"
    exit 1
  fi
elif [ "$buildType" = "release" -o "$buildType" = "beta" ]; then
  if [ "$buildType" = "beta" ]; then
    FetchWebRolling
  else
    FetchWebRelease
  fi
  if [ "$dockerType" = "docker" ]; then
    BuildDocker
  elif [ "$dockerType" = "docker-multiplatform" ]; then
    BuildDockerMultiplatform
  elif [ "$dockerType" = "web" ]; then
    echo "web only"
  else
    BuildRelease
    MakeRelease "md5.txt"
  fi
elif [ "$buildType" = "prepare" ]; then
  if [ "$dockerType" = "docker-multiplatform" ]; then
    PrepareBuildDockerMusl
  fi
elif [ "$buildType" = "zip" ]; then
  if [ -n "$otherParam" ]; then
    MakeRelease "$otherParam.txt"
  elif [ -n "$dockerType" ]; then
    MakeRelease "$dockerType.txt"
  else
    MakeRelease "md5.txt"
  fi
else
  echo -e "Parameter error"
  echo -e "Usage: $0 {dev|beta|release|zip|prepare} [docker|docker-multiplatform|web] [other_params]"
  echo -e "Examples:"
  echo -e "  $0 dev"
  echo -e "  $0 dev docker"
  echo -e "  $0 release"
  echo -e "  $0 release docker"
fi
