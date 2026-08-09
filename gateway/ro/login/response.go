package login

import (
	"encoding/binary"
	"log"
)


type LoginResult struct {

	Success bool

	AccountID uint32

	LoginID1 uint32

	LoginID2 uint32

	Sex byte
}



func Decode(data []byte) LoginResult {


	result := LoginResult{}



	if len(data) < 17 {

		return result

	}



	packetID :=
		binary.LittleEndian.Uint16(
			data[2:4],
		)



	log.Printf(
		"LOGIN RESPONSE ID=0x%04x",
		packetID,
	)



	switch packetID {


	case 0x00e0:


		result.Success = true



		result.LoginID1 =
			binary.LittleEndian.Uint32(
				data[4:8],
			)



		result.AccountID =
			binary.LittleEndian.Uint32(
				data[8:12],
			)



		result.LoginID2 =
			binary.LittleEndian.Uint32(
				data[12:16],
			)



		result.Sex =
			data[16]



		log.Printf(
			"LOGIN OK account=%d login1=%d login2=%d sex=%d",
			result.AccountID,
			result.LoginID1,
			result.LoginID2,
			result.Sex,
		)



	case 0x083e:


		log.Println(
			"LOGIN FAILED",
		)



	default:


		log.Printf(
			"UNKNOWN LOGIN PACKET 0x%04x",
			packetID,
		)

	}



	return result

}