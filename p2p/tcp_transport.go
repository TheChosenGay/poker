package p2p

import (
	"bytes"
	"io"
	"log"
	"net"
)

type Message struct {
	Payload io.Reader
	From    string
}

type Peer struct {
	conn     net.Conn
	outBound bool
}

func (p *Peer) Send(msg []byte) error {
	_, err := p.conn.Write(msg)
	if err != nil {
		return err
	}
	return nil
}

func (p *Peer) ReadLoop(msgCh chan *Message) error {
	buf := make([]byte, 1024)
	for {
		n, err := p.conn.Read(buf)
		if err != nil {
			return err
		}
		log.Printf("received message from %s: %s", p.conn.RemoteAddr().String(), string(buf[:n]))
		msgCh <- &Message{
			Payload: bytes.NewBuffer(buf[:n]),
			From:    p.conn.RemoteAddr().String(),
		}
	}

}

type TCPTransport struct {
	listenAddr  string
	peerHandler HandlePeerFunc
}

func NewTCPTransport(listenAddr string, peerHandler HandlePeerFunc) *TCPTransport {
	return &TCPTransport{
		listenAddr:  listenAddr,
		peerHandler: peerHandler,
	}
}

type HandlePeerFunc func(*Peer)

func (t *TCPTransport) ListenAndServe() error {
	listener, err := net.Listen("tcp", t.listenAddr)
	if err != nil {
		return err
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error", err)
			continue
		}
		peer := &Peer{
			conn:     conn,
			outBound: false,
		}
		go t.peerHandler(peer)
	}
}
