# Pocker

`Pocker` is a decentralized poker game support for trading.





## Framework Design

**Key Problems**

+ how to manage connection and peer (**maybe need a peer register and handshake protocol after register a plain conneciton.**)
+ how to route and use what to transfer msg
    + **server route** / handler route ? -> use a msg handler interface.
    + channel to transfer msg for sake of sync. / callback function with msg params.


```markdown

server start ---> accept loop
                |
                |--> add / delete peer by go channels.  handlePeer
                |
                |--> read loop from peer conn 
                        |
                        |--> send msg to msg channel in server.


```


## TODO

+ Communication Protocol