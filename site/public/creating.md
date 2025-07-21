---
title: so you want to learn to make an ssh app pt. 1
---
## how

First of all, pick a language which has an SSH server library. This is how you make your app accessible over SSH. Here are some examples.

&nbsp;

- Go: [github.com/gliderlabs/ssh](https://github.com/gliderlabs/ssh)
- Python: [github.com/paramiko/paramiko](https://github.com/paramiko/paramiko)
- JavaScript (Node.js): [github.com/mscdex/ssh2](https://github.com/mscdex/ssh2)
- Rust: [github.com/Eugeny/russh](https://github.com/Eugeny/russh)

&nbsp;

For more cool links, check [here](https://github.com/moul/awesome-ssh) (and specifically [here](https://github.com/moul/awesome-ssh?tab=readme-ov-file#libraries) for libraries)

&nbsp;

You don't have to go super low-level - honestly, it's probably easier if you didn't but if you want to challenge yourself, go ahead. [Wish](https://github.com/charmbracelet/wish) is a framework made specifically for creating SSH apps!


## interfaces

TUI libraries can make your programs look great, particularly if you want to handle user interactions.

&nbsp;

- Go [github.com/charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea)
- Python [github.com/Textualize/textual](https://github.com/Textualize/textual)
- JavaScript (Node.js): [github.com/chjj/blessed](github.com/chjj/blessed)
- Rust [github.com/ratatui/ratatui](https://github.com/ratatui/ratatui)

&nbsp;

## what to make?

Literally anything! Don't restrict yourself to basic CLI apps. You can get a lot of information about the user simply from them SSH'ing (a good example of this is `ssh whoami.filippo.io`). You can make: 

&nbsp;

- Games ([`ssh -p 8080 -l magnetic magneticscrolls.net`](https://magneticscrolls.net), [`ssh sshtron.zachlatta.com`](https://github.com/zachlatta/sshtron))
- Chatrooms ([`ssh devzat.hackclub.com`](https://github.com/quackduck/devzat), [`ssh ssh.chat`](https://github.com/shazow/ssh-chat))
- CTF-style challenges ([`ssh bandit0@bandit.labs.overthewire.org -p 2220`](https://overthewire.org/wargames/))
- Other things ([`ssh guestbook.phthallo.com -p 2222`](https://github.com/phthallo/guestbook))

&nbsp;

Remember that your final app will be something that's online all (ish) of the time, so think about how this can be used to create cool interactive, multiplayer/multi-user experiences for others.

## a note on colours

If you intend on using colours to theme your app, note that some terminals can't render them correctly at all. Try printing `\u001b[32mfoobar\u001b[39m` to your console to see if your terminal does. If it's green, it does support colours.

When SSHing, you may also need to run `export TERM=xterm-256color`/otherwise set the environment variable TERM to force colours in your session.