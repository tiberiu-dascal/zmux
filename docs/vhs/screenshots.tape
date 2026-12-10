# Takes the README screenshots into assets/. Run with `make screenshots`.
Set Shell "bash"
Set FontSize 16
Set Width 1280
Set Height 720
Set Padding 12
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms

Hide
Type "export XDG_CONFIG_HOME=/tmp/zmux-demo-config PS1='' && clear"
Enter
Type "cd /tmp/zmux-demo && zmux"
Enter
Sleep 1s
Show

# explorer with preview and info
Type "G"
Sleep 1s
Screenshot assets/explorer.png
Sleep 500ms

# explorer search
Type "/"
Type "zip"
Sleep 500ms
Screenshot assets/explorer-search.png
Sleep 500ms
Escape

# archive search
Type "p"
Sleep 1s
Type "/"
Type "index"
Sleep 500ms
Screenshot assets/archive-search.png
Sleep 500ms
Escape
Escape
Type "e"

# large archive notice
Type "g"
Sleep 300ms
Type "l"
Sleep 500ms
Type "G"
Sleep 1s
Screenshot assets/large-archive.png
Sleep 500ms
Type "h"
Sleep 500ms

# password protected archive and its prompt
Type "G"
Sleep 300ms
Type "kk"
Sleep 1s
Screenshot assets/password-protected.png
Sleep 500ms
Type "l"
Sleep 500ms
Screenshot assets/password-prompt.png
Sleep 500ms
Escape

# create dialog: format list, then a password-protected zip
Type "k"
Sleep 300ms
Type " "
Sleep 300ms
Type "j"
Sleep 300ms
Type " "
Sleep 300ms
Type "a"
Sleep 500ms
Tab
Enter
Sleep 500ms
Screenshot assets/create-archive.png
Sleep 500ms
Up
Up
Enter
Tab
Tab
Tab
Type "demo123"
Tab
Type "demo123"
Sleep 500ms
Screenshot assets/create-password.png
Sleep 500ms
Escape

# add the marked files to an existing archive
Type "A"
Sleep 500ms
Screenshot assets/append.png
Sleep 500ms
Escape

# progress of a large create: unmark the two files, mark the videos folder
Type "g"
Type "jjjjjjjj"
Sleep 300ms
Type " "
Sleep 300ms
Type "j"
Sleep 300ms
Type " "
Sleep 300ms
Type "g"
Type "jjjj"
Sleep 300ms
Type " "
Sleep 300ms
Type "a"
Sleep 500ms
Enter
Sleep 3s
Screenshot assets/progress.png
Sleep 500ms
Ctrl+C
Sleep 1s
