package main

import (
	"time"

	"github.com/TheChosenGay/poker/p2p"
)

func main() {
	opts := p2p.ServerOpts{ListenAddr: ":3000", GameVariant: p2p.TexasHoldem, Version: "1.0.0"}

	s := p2p.NewServer(opts)

	go s.Start()
	time.Sleep(time.Second * 1)

	remoteOpts := p2p.ServerOpts{ListenAddr: ":3001", GameVariant: p2p.TexasHoldem, Version: "1.0.0"}
	remoteServer := p2p.NewServer(remoteOpts)
	go remoteServer.Start()
	remoteServer.Connect(":3000")

	select {}
}
