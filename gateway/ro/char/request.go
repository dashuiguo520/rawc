package char


import (
	"bytes"
	"encoding/binary"
)



// 0x0065
//
// Client -> Char Server
//
// 登录角色服务器


func EncodeLogin(

	accountID uint32,

	loginID1 uint32,

	loginID2 uint32,

) []byte {



	buf :=
	bytes.NewBuffer(nil)



	// packet id

	binary.Write(
		buf,
		binary.LittleEndian,
		uint16(0x0065),
	)



	// account id

	binary.Write(
		buf,
		binary.LittleEndian,
		accountID,
	)



	// login id1

	binary.Write(
		buf,
		binary.LittleEndian,
		loginID1,
	)



	// login id2

	binary.Write(
		buf,
		binary.LittleEndian,
		loginID2,
	)



	// sex

	buf.WriteByte(0)



	return buf.Bytes()

}