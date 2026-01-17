package p2p

import (
	"fmt"
	"net"
)

type Peer struct {
	conn net.Conn
}

func (p *Peer) Send(msg []byte) error {
	_, err := p.conn.Write(msg)
	if err != nil {
		return err
	}
	return nil
}

type ServerOpts struct {
	ListenAddr string
}

type Server struct {
	opts ServerOpts

	listener net.Listener

	// mu        sync.RWMutex // we have channel to add peer, so we don't need to lock the map
	peers     map[net.Addr]*Peer
	addPeerCh chan *Peer // channel substitutes for the mutex.
	delPeerCh chan *Peer
}

func NewServer(opts ServerOpts) *Server {
	return &Server{
		opts:      opts,
		peers:     make(map[net.Addr]*Peer),
		addPeerCh: make(chan *Peer),
		delPeerCh: make(chan *Peer),
	}
}

func (s *Server) Start() {
	go s.loop()

	if err := s.listen(); err != nil {
		panic(err)
	}
	fmt.Println("server is running on", s.opts.ListenAddr)
	s.acceptLoop()
}

func (s *Server) Connect(addr string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
		return err
	}
	peer := &Peer{
		conn: conn,
	}
	peer.Send([]byte("Hello, I'm a new peer"))
	s.handlePeer(peer)
	return nil
}

func (s *Server) listen() error {
	listener, err := net.Listen("tcp", s.opts.ListenAddr)
	if err != nil {
		return err
	}
	s.listener = listener
	return nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			fmt.Println("accept error", err)
			continue
		}

		peer := &Peer{
			conn: conn,
		}
		peer.Send([]byte("Welcome to the server"))

		go s.handlePeer(peer)
	}
}

func (s *Server) loop() {
	for {
		select {
		case peer := <-s.addPeerCh:
			fmt.Printf("server[%s] new peer joined: %s\n", s.opts.ListenAddr, peer.conn.RemoteAddr())
			s.peers[peer.conn.RemoteAddr()] = peer
		case peer := <-s.delPeerCh:
			delete(s.peers, peer.conn.RemoteAddr())
			fmt.Printf("peer %s: left.", peer.conn.RemoteAddr())
			peer.conn.Close()
		}
	}

}

func (s *Server) handlePeer(peer *Peer) {
	s.addPeerCh <- peer
	buf := make([]byte, 1024)
	for {
		n, err := peer.conn.Read(buf)
		if err != nil {
			fmt.Println("read error", err)
			break
		}
		fmt.Printf("received from %s  messsages: %s\n", peer.conn.RemoteAddr(), string(buf[:n]))
	}
	s.delPeerCh <- peer
}
