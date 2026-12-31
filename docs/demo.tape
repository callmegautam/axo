Output docs/demo.gif
Set Shell "bash"
Set FontSize 18
Set Width 1000
Set Height 560
Set TypingSpeed 60ms

Hide
Type `export PATH=$HOME/.local/bin:$PATH; tmux -L axo-demo -f /dev/null new-session 'bash --rcfile docs/demo.bashrc -i' ';' set status off`
Enter
Sleep 2s
Type `clear`
Enter
Sleep 1s
Show

Type `printf 'build ok\n3 tests passed\n'`
Enter
Sleep 1s
Type "axo last --print"
Enter
Sleep 2s
Type "axo last -c --md --print"
Enter
Sleep 2s
Type "clear"
Enter
Type "axo time 1798675200"
Enter
Sleep 2s
Type "axo secret -l 24"
Enter
Sleep 2s
Hide
Type "tmux kill-server"
Enter
