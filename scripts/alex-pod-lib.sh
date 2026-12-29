# Shared by the alex-pod scripts; source it from the repo root.
export MSYS_NO_PATHCONV=1
CONTAINER=hexdek-dev # Go is only installed in this container

# send_tree DIR SCRIPT [ARGS]: put the project as it is now (uncommitted work
# included, line endings as git stores them) in a fresh DIR in the container,
# then run SCRIPT there. A second run on the same DIR waits for the first.
send_tree() {
  local dir=$1 script=$2 index tree; shift 2
  docker start $CONTAINER >/dev/null
  index=$(git rev-parse --git-dir)/alex-pod-index.$$
  cp "$(git rev-parse --git-path index)" "$index"
  GIT_INDEX_FILE=$index git add -A
  tree=$(GIT_INDEX_FILE=$index git write-tree); rm -f "$index"
  git -c core.autocrlf=false archive "$tree" | docker exec -i $CONTAINER bash -c '
    set -e; dir=$1; script=$2; shift 2
    mkdir -p /tmp/alex-pod/rules; exec 9>"$dir.lock"; flock 9
    rm -rf "$dir"; mkdir -p "$dir"; tar x -C "$dir"
    # The card data is too big for git: keep a copy next to the trees.
    for f in oracle-cards.json ast_dataset.jsonl; do
      cp -u -p /src/data/rules/$f /tmp/alex-pod/rules/; ln -sf /tmp/alex-pod/rules/$f "$dir/data/rules/$f"
    done
    cd "$dir"; exec bash -c "$script" alex-pod "$@" </dev/null' _ "$dir" "$script" "$@"
}
