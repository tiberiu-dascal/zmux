# Records the README demo GIF into assets/. Run with `make screenshots`.
Output assets/demo.gif
Set Shell "bash"
Set FontSize 15
Set Width 1100
Set Height 620
Set Padding 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 80ms
Set Framerate 20

Hide
Type "export XDG_CONFIG_HOME=/tmp/zmux-demo-config PS1='' && clear"
Enter
Type "cd /tmp/zmux-demo && zmux"
Enter
Sleep 1s
Show

# preview an archive
Type "G"
Sleep 2s

# filter the folder
Type "/"
Type "photos"
Sleep 1500ms
Enter
Sleep 1s
Escape
Sleep 500ms

# browse and search inside an archive
Type "G"
Sleep 500ms
Type "p"
Sleep 1500ms
Type "/"
Type "index"
Sleep 2s
Escape
Escape
Sleep 500ms
Type "e"
Sleep 500ms

# create an archive from marked files
Type "g"
Type "jjjjjj"
Sleep 400ms
Type " "
Sleep 400ms
Type "jjj"
Type " "
Sleep 800ms
Type "a"
Sleep 2s
Enter
Sleep 1500ms
Enter
Sleep 600ms

# add a file to it
Type "/"
Type "report"
Enter
Sleep 400ms
Type " "
Sleep 600ms
Escape
Sleep 300ms
Type "/"
Type "archive"
Enter
Sleep 800ms
Type "A"
Sleep 2s
Enter
Sleep 1500ms
Enter
Sleep 600ms

# look inside the result
Type "p"
Sleep 2500ms
