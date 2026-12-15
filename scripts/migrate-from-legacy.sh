#!/usr/bin/env bash
# Migrate a project directory from the legacy product name to AgentDeck.
#
#   ./scripts/migrate-from-legacy.sh ~/path/to/project
#
# Renames the env-var prefix in .env and WORKFLOW*.md, the SQLite database,
# and the per-workspace status directory. A timestamped backup of every file it
# edits is kept in .migration-backup-<timestamp>/.
set -euo pipefail

dir="${1:?usage: migrate-from-legacy.sh <project-dir>}"
cd "$dir"

backup=".migration-backup-$(date +%Y%m%d%H%M%S)"
mkdir -p "$backup"

echo "Migrating $dir"

if [ -f .env ] && grep -q '^SORTIE_' .env; then
  cp .env "$backup/.env"
  perl -pi -e 's/^SORTIE_/AGENTDECK_/' .env
  echo "  .env: SORTIE_* -> AGENTDECK_*"
fi

for f in WORKFLOW*.md; do
  [ -f "$f" ] || continue
  if grep -q 'SORTIE_' "$f"; then
    cp "$f" "$backup/$f"
    perl -pi -e 's/SORTIE_/AGENTDECK_/g' "$f"
    echo "  $f: SORTIE_* -> AGENTDECK_*"
  fi
done

for suffix in "" "-wal" "-shm"; do
  if [ -e ".sortie.db$suffix" ]; then
    mv ".sortie.db$suffix" ".agentdeck.db$suffix"
    echo "  .sortie.db$suffix -> .agentdeck.db$suffix"
  fi
done

if [ -d .sortie ]; then
  mv .sortie .agentdeck
  echo "  .sortie/ -> .agentdeck/"
fi

cat <<'EOS'

Done. Two things this script cannot do:
  - tracker labels: rename sortie:review -> agentdeck:review and
    sortie:fix -> agentdeck:fix, or set reactions.label_commands explicitly
  - scripts outside WORKFLOW*.md that read SORTIE_* environment variables

Stop the old process before migrating its database.
EOS
