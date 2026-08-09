package login


import (

	"bytes"

	"encoding/binary"

	"log"

)





// PACKET_CA_LOGIN
//
// rAthena PACKETVER 20250716
//
// struct:
//
// int16  packetType
// uint32 version
// char   username[24]
// char   password[24]
// uint8  clienttype
//
// HEADER_CA_LOGIN = 0x0064
//

func Encode(

	userid string,

	password string,

) []byte {



	log.Printf(
		"LOGIN REQUEST user=%s password=%s",
		userid,
		password,
	)





	buf :=
	bytes.NewBuffer(nil)






	//
	// packetType
	//
	// HEADER_CA_LOGIN
	//

	binary.Write(
		buf,
		binary.LittleEndian,
		uint16(0x0064),
	)






	//
	// client version
	//
	// PACKETVER 20250716
	//

	binary.Write(
		buf,
		binary.LittleEndian,
		uint32(0),
	)






	//
	// username
	// 24 bytes
	//

	user :=
	make(
		[]byte,
		24,
	)



	copy(
		user,
		[]byte(userid),
	)



	buf.Write(
		user,
	)







	//
	// password
	// 24 bytes
	//

	pass :=
	make(
		[]byte,
		24,
	)



	copy(
		pass,
		[]byte(password),
	)



	buf.Write(
		pass,
	)







	//
	// clienttype
	//

	buf.WriteByte(
		1,
	)







	packet :=
	buf.Bytes()



	log.Printf(
		"LOGIN PACKET SIZE=%d DATA=%x",
		len(packet),
		packet,
	)



	return packet

}