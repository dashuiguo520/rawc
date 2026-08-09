package session


import "net"



type PlayerSession struct {


	WebSocket interface{}


	LoginConn net.Conn


	AccountID uint32


	LoginID1 uint32


	LoginID2 uint32


}
