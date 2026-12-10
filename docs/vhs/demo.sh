#!/bin/sh
# Builds the sample folder the screenshots are taken in: demo.sh <dir>
set -eu
d=${1:?usage: demo.sh <dir>}
rm -rf "$d"
mkdir -p "$d/videos" "$d/projects/website/src" "$d/projects/website/docs" "$d/photos" "$d/music" "$d/backups"
cd "$d"
for n in index.html style.css app.js; do echo "$n" > projects/website/src/$n; done
echo "# Website" > projects/website/README.md
echo "guide" > projects/website/docs/guide.md
echo "notes" > projects/website/docs/notes.txt
for n in beach mountain city forest; do head -c 20000 /dev/urandom > photos/$n.jpg; done
for n in intro theme outro; do head -c 30000 /dev/urandom > music/$n.mp3; done
echo "Meeting notes" > notes.txt
echo "Shopping list" > todo.txt
echo "Q3 report" > report.pdf
tar -czf backups/logs-2026-01.tar.gz projects
tar -czf backups/logs-2026-02.tar.gz photos
tar -czf backups/logs-2026-03.tar.gz music
zip -qr website.zip projects/website
zip -qr photos.zip photos
tar -cJf music.tar.xz music
7z a -bso0 -bsp0 -pdemo123 -mhe=on secret.7z projects >/dev/null
cp backups/logs-2026-01.tar.gz backups/server-backup.tar.gz
truncate -s 210M backups/server-backup.tar.gz
for n in 1 2 3; do head -c 150M /dev/urandom > videos/clip$n.mp4; done
