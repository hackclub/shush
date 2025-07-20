## basics
it's cool and easy! i promise! this guide will be mainly oriented around nest but also add tips for if you're using your own server.

first of all - do you have access to your own server? if not, sign up for [nest](https://guides.hackclub.app), which is a shared linux server for hack clubbers. (i'm a very big nest fan, if you can't tell)

you can do that by checking out [quetzal](https://hackclub.slack.com/archives/D078JDWQ0RY). make sure your identity has been verified as a high schooler on [identity.hackclub.com](https://identity.hackclub.com)

## ssh keys
*note: the [nest quickstart](https://guides.hackclub.app/index.php/Quickstart) will walk you through this.*

ordinarily, servers don't just let random people connect whenever they want, particularly if this is a server you're hosting cool important and top secret things on. so, how do we recognise that the person connecting is someone who's actually allowed to? 

&nbsp;

we use something called **ssh keys**! 

&nbsp;

open a terminal or command prompt and run `ssh-keygen -t ed25519`. follow the prompts - for this tutorial, you don't need to set a passphrase.

&nbsp;

you've just generated two files in the ~/.ssh folder - collectively, they are an ssh key pair. one will have a `.pub` file extension and the other will not have anything (if you don't see this, you might need to enable viewing file extensions in file explorer/finder/whatever else).

&nbsp;

when you set up quetzal for using nest, it'll ask you for your ssh public key. this is the one with the `.pub` extension. 

in the future, you'll come across a bunch of services which ask you for your ssh public key. this is safe to give out. what you should be keeping private is your aptly named private key. 

&nbsp;

behind the scenes, nest is adding your public key to the ~/.ssh/authorized_keys file in your user directory. this way, the server knows that if it detects an incoming connection and recognises your ssh key from that, that it should be allowing the connection.