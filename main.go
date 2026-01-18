package main

import (
	"time"

	"github.com/TheChosenGay/poker/p2p"
)

func main() {
	opts := p2p.ServerOpts{ListenAddr: ":3000", GameVariant: p2p.TexasHoldem, Version: "1.0.0", GameState: p2p.NewGameState(false)}

	s := p2p.NewServer(opts)

	go s.Start()
	time.Sleep(time.Second * 1)

	gameState := p2p.NewGameState(false)
	remoteOpts := p2p.ServerOpts{ListenAddr: ":3001", GameVariant: p2p.TexasHoldem, Version: "1.0.0", GameState: gameState}
	remoteServer := p2p.NewServer(remoteOpts)
	go remoteServer.Start()
	remoteServer.Connect(":3000")

	select {}
}
