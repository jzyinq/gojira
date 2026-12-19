# Worklogs screen: add, edit, delete, browse. Recorded by demo/record.sh.
Output docs/worklogs.gif

Set Shell bash
# Dracula, but with a blue that looks blue: gojira uses it for overtime.
Set Theme { "name": "gojira", "black": "#21222c", "red": "#ff5555", "green": "#50fa7b", "yellow": "#f1fa8c", "blue": "#4d8dff", "magenta": "#ff79c6", "cyan": "#8be9fd", "white": "#f8f8f2", "brightBlack": "#6c6c6c", "brightRed": "#ff6e6e", "brightGreen": "#69ff94", "brightYellow": "#ffffa5", "brightBlue": "#6ea3ff", "brightMagenta": "#ff92df", "brightCyan": "#a4ffff", "brightWhite": "#ffffff", "background": "#282a36", "foreground": "#f8f8f2", "selection": "#44475a", "cursor": "#f8f8f2" }
Set FontSize 18
Set Width 1280
Set Height 730
Set Padding 16
Set Framerate 20
Set TypingSpeed 70ms

Type "gojira worklogs"
Sleep 500ms
Enter
# On weekends record.sh goes back to the last working day here, off camera.
#BACK
Sleep 3s

# Add a worklog from the latest issues
Tab
Sleep 400ms
Down@250ms 3
Sleep 500ms
Enter
Sleep 600ms
Type "1h30m"
Sleep 300ms
Tab
Type "ranking tweaks"
Sleep 400ms
Tab
Sleep 300ms
Enter
Sleep 2500ms

# Edit an existing one, which makes it 9h, so overtime. Adding has moved the focus to the worklogs.
Down@300ms 1
Sleep 500ms
Enter
Sleep 700ms
Backspace@120ms 2
Type "4h"
Sleep 400ms
Tab@250ms 2
Sleep 400ms
Enter
Sleep 2500ms

# Delete the one logged on the wrong ticket, back to 8h
Down@300ms 3
Sleep 700ms
Delete
Sleep 1200ms
Enter
Sleep 2500ms
Screenshot docs/worklogs.png
Sleep 500ms

# Look at the previous days: a full one, overtime and a holiday
Left@1200ms 3
Sleep 600ms
Right@500ms 3
Sleep 2s
