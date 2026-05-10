#!/usr/bin/env bash
#
# Bootstraps the Kompass git history as a series of small, incremental commits
# that mirror how the project would have been built in the open. It also runs
# `go mod tidy` (which generates go.sum) and builds/tests the tree.
#
# Requirements: git, go 1.24+, and network access for `go mod tidy`.
# Usage: from the repository root, run `bash scripts/init-git.sh`.
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -d .git ]; then
  echo "error: .git already exists; refusing to overwrite history" >&2
  exit 1
fi

git init -q
git config user.name  "${GIT_AUTHOR_NAME:-Kompass}"
git config user.email "${GIT_AUTHOR_EMAIL:-kompass@example.com}"

commit() { # $1 = message; remaining args = paths to stage
  local msg="$1"; shift
  git add -- "$@"
  git commit -q -m "$msg"
  echo "  ✓ $msg"
}

echo "Creating commit history..."
commit "chore: initialize repository"          .gitignore .editorconfig LICENSE
commit "docs: add project vision"              README.md config.yaml
commit "build: add go module and makefile"     go.mod Makefile
commit "feat: add core domain model"           internal/model
commit "feat: add configuration loading"       internal/config
commit "feat: implement service discovery"     internal/registry
commit "feat: integrate cloud spanner storage" internal/storage
commit "feat: add health polling"              internal/health
commit "feat: implement dependency graph"      internal/graph
commit "feat: add application catalog core"    internal/catalog
commit "feat: expose REST api"                 internal/api/server.go internal/api/handlers.go internal/api/server_test.go
commit "feat: add html dashboard"              internal/api/dashboard.go internal/api/templates
commit "feat: wire kompass entrypoint"         cmd/kompass
commit "chore: add git bootstrap script"       scripts/init-git.sh

echo "Running go mod tidy (needs network)..."
go mod tidy
commit "build: pin dependencies with go.sum"   go.mod go.sum

echo "Building and testing..."
go build ./...
go test ./...

echo
echo "Done. $(git rev-list --count HEAD) commits created."
git --no-pager log --oneline
