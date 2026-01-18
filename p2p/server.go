package p2p

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/sirupsen/logrus"
)

type GameVariant int

const (
	TexasHoldem GameVariant = iota
	Other
)

type ServerOpts struct {
	Version     string
	GameVariant GameVariant
	ListenAddr  string
	GameState   GameState
}

type Server struct {
	opts ServerOpts

	listener net.Listener

	// mu        sync.RWMutex // we have channel to add peer, so we don't need to lock the map
	peers     map[net.Addr]*Peer
	addPeerCh chan *Peer // channel substitutes for the mutex.
	delPeerCh chan *Peer

	msgCh chan *Message

	transport *TCPTransport
}

func NewServer(opts ServerOpts) *Server {
	s := &Server{
		opts:      opts,
		peers:     make(map[net.Addr]*Peer),
		addPeerCh: make(chan *Peer),
		delPeerCh: make(chan *Peer),
	}

	s.transport = NewTCPTransport(opts.ListenAddr, s.handlePeer)
	return s
}

func (s *Server) Start() {
	go s.loop()
	if err := s.transport.ListenAndServe(); err != nil {
		panic(err)
	}
}

func (s *Server) Connect(addr string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	peer := &Peer{
		conn:     conn,
		outBound: true,
	}
	s.handlePeer(peer)
	return nil
}

func (s *Server) loop() {
	for {
		select {
		case peer := <-s.addPeerCh:
			if err := s.sendHandshake(peer); err != nil {
				logrus.WithField("send handshake", logrus.Fields{
					"listen_addr": s.opts.ListenAddr,
					"remote_addr": peer.conn.RemoteAddr().String(),
					"error":       err,
				}).Error("send handshake error")
				s.delPeerCh <- peer
				continue
			}
			if err := s.handshake(peer); err != nil {
				logrus.WithField("handshake error", logrus.Fields{
					"listen_addr": s.opts.ListenAddr,
					"remote_addr": peer.conn.RemoteAddr().String(),
					"error":       err,
				}).Error("handshake error")
				peer.Send([]byte("handshake failed, error: " + err.Error()))
				s.delPeerCh <- peer
				continue
			}
			s.peers[peer.conn.RemoteAddr()] = peer
			// peer start to read loop
			if err := peer.ReadLoop(s.msgCh); err != nil {
				log.Println("read loop error", err)
			}
		case peer := <-s.delPeerCh:
			delete(s.peers, peer.conn.RemoteAddr())
			fmt.Printf("peer %s: left.", peer.conn.RemoteAddr())
			peer.conn.Close()
		case msg := <-s.msgCh:
			if err := s.handleMsg(msg); err != nil {
				continue
			}
		}
	}

}

type HandshakeMsg struct {
	Version     string      `json:"version"`
	GameVariant GameVariant `json:"game_variant"`
	GameState   GameState   `json:"game_state"`
}

func (s *Server) sendHandshake(peer *Peer) error {
	hsMsg := &HandshakeMsg{
		Version:     s.opts.Version,
		GameVariant: s.opts.GameVariant,
		GameState:   s.opts.GameState,
	}
	if err := json.NewEncoder(peer.conn).Encode(hsMsg); err != nil {
		return err
	}
	return nil
}

func (s *Server) handshake(peer *Peer) error {
	hsMsg := &HandshakeMsg{}
	if err := json.NewDecoder(peer.conn).Decode(hsMsg); err != nil {
		return err
	}
	if hsMsg.Version != s.opts.Version {
		return fmt.Errorf("Handshake failed, version mismatch: %s != %s", hsMsg.Version, s.opts.Version)
	}
	if hsMsg.GameVariant != s.opts.GameVariant {
		return fmt.Errorf("Handshake failed, game variant mismatch: %d != %d", hsMsg.GameVariant, s.opts.GameVariant)
	}

	if s.opts.GameState.Status != GameStatusWaiting || hsMsg.GameState.Status != GameStatusWaiting {
		return fmt.Errorf("handshake failed, game state must be waiting:: %s != %s", s.opts.GameState.Status, hsMsg.GameState.Status)
	}

	logrus.WithField("handshake", logrus.Fields{
		"remote_addr": peer.conn.RemoteAddr().String(),
		"version":     hsMsg.Version,
		"gamevariant": hsMsg.GameVariant,
	}).Info(fmt.Sprintf("server: %s, handshake success. peer joined.", s.opts.ListenAddr))
	return nil
}

func (c *Server) handleMsg(msg *Message) error {
	pMsg, err := io.ReadAll(msg.Payload)
	if err != nil {
		return err
	}
	log.Printf("received message from %s: %s", msg.From, string(pMsg))
	return nil
}

func (s *Server) handlePeer(peer *Peer) {
	s.addPeerCh <- peer
}
