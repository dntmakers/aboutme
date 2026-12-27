# shellcheck shell=bash disable=SC2034,SC2154

known_migrations=' '
known_documents=' '

database_refuse() {
  say "$1; refusing $tag"
  return 1
}

read_known_versions() {
  local dir=apps/server/migrations manifest=packages/schema/released-versions.json
  local entries line entry_re text versions number
  entry_re="^100644 blob [0-9a-f]{40,64}"$'\t'"$dir/0*([1-9][0-9]{0,8})_[A-Za-z0-9_]+\\.sql\$"
  entries=$(git -C "$here" ls-tree --full-tree "$commit" -- "$dir/") || {
    database_refuse "could not list $dir"
    return 1
  }
  while IFS= read -r line; do
    [[ $line == *.sql || $line == *'.sql"' ]] || continue
    [[ $line =~ $entry_re && $known_migrations != *" ${BASH_REMATCH[1]} "* ]] || {
      database_refuse "$dir holds an unexpected migration entry"
      return 1
    }
    known_migrations+="${BASH_REMATCH[1]} "
  done <<<"$entries"
  [[ $known_migrations != ' ' ]] || {
    database_refuse "$dir holds no migration"
    return 1
  }
  line=$(git -C "$here" ls-tree --full-tree "$commit" -- "$manifest") &&
    [[ $line =~ ^100644\ blob\ [0-9a-f]{40,64}$'\t'"$manifest"$ ]] &&
    text=$(git -C "$here" show "$commit:$manifest") &&
    versions=$(jq -ers '
      select(length == 1) | .[0].acceptedVersions
      | select(type == "array" and length > 0 and length == (unique | length)
          and all(.[]; type == "number" and . >= 1 and . <= 999999999 and . == floor))
      | map(tostring) | join(" ")' <<<"$text" 2>/dev/null) &&
    [[ $versions =~ ^[1-9][0-9]*(\ [1-9][0-9]*)*$ ]] || {
    database_refuse "could not read the accepted document versions in $manifest"
    return 1
  }
  for number in $versions; do known_documents+="$number "; done
}

check_database() {
  local mode=$1 state list='([1-9][0-9]{0,8}(,[1-9][0-9]{0,8})*)?' shape
  local applied documents number unknown='' unread='' missing='' covered=1
  state=$(step database-versions) || {
    next_step="check PostgreSQL on the host with 'sudo systemctl status postgresql@18-main', then run the same command again"
    database_refuse "could not read the database versions"
    return 1
  }
  shape="^migrations=$list;documents=$list\$"
  [[ $state =~ $shape ]] && applied=${BASH_REMATCH[1]} documents=${BASH_REMATCH[3]} &&
    [[ -n $applied || $mode == first-deploy ]] || {
    next_step="check the aboutme database on the host, then run the same command again"
    database_refuse "the host sent a malformed or empty database state"
    return 1
  }
  for number in ${applied//,/ }; do
    [[ $known_migrations == *" $number "* ]] || unknown+=" $number"
  done
  for number in ${documents//,/ }; do
    [[ $known_documents == *" $number "* ]] || unread+=" $number"
  done
  if [[ $mode == rollback ]]; then
    for number in $known_migrations; do
      [[ ,$applied, == *",$number,"* ]] || missing+=" $number"
    done
  fi
  if [[ -n $unknown ]]; then
    say "refused: the database holds migrations that $tag does not have:$unknown"
    covered=0
  fi
  if [[ -n $unread ]]; then
    say "refused: the database holds document versions that $tag does not read:$unread"
    covered=0
  fi
  if [[ -n $missing ]]; then
    say "refused: the database lacks migrations that $tag needs and a rollback runs none:$missing"
    covered=0
  fi
  if ((!covered)); then
    next_step="deploy a release that has every version named above, or restore the database first (docs/runbooks/deploy.md, \"Rollback\")"
    [[ -n $unknown$unread ]] || next_step="run deploy.sh $tag without --rollback, which applies them"
    return 1
  fi
}
