package ro


import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"time"
)



func ReadPacket(
	conn net.Conn,
)(
	[]byte,
	error,
){


	lengthBuf :=
	make([]byte,2)



	_,err :=
	io.ReadFull(
		conn,
		lengthBuf,
	)


	if err != nil {
		return nil,err
	}



	length :=
	binary.LittleEndian.Uint16(
		lengthBuf,
	)



	log.Printf(
		"PACKET LENGTH=%d",
		length,
	)



	// 等待更多TCP数据

	conn.SetReadDeadline(
		time.Now().Add(
			500*time.Millisecond,
		),
	)



	buf :=
	make([]byte,4096)



	n,err :=
	conn.Read(buf)



	if err!=nil {

		return append(lengthBuf,buf[:n]...),nil

	}



	packet :=
	append(
		lengthBuf,
		buf[:n]...,
	)



	log.Printf(
		"PACKET REAL SIZE=%d",
		len(packet),
	)



	if len(packet)>=4 {


		id :=
		binary.LittleEndian.Uint16(
			packet[2:4],
		)


		log.Printf(
			"PACKET ID=0x%04x",
			id,
		)

	}



	return packet,nil

}