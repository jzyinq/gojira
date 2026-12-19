# Worklogs screen: add, edit, browse. Recorded by demo/record.sh.
Output docs/worklogs.gif

Set Shell bash
Set Theme "Dracula"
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

# Edit an existing one, which completes the day. Adding has moved the focus to the worklogs.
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
Screenshot docs/worklogs.png
Sleep 500ms

# Look at the previous days
Left@900ms 3
Sleep 600ms
Right@500ms 3
Sleep 2s
