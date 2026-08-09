package char


import (

	"encoding/binary"

	"log"

)





type Character struct {


	ID uint32


	Name string


	Level uint16


	Job uint16

}





func DecodeCharacterList(
	data []byte,
)([]Character,error){



	if len(data)<4 {

		return nil,nil

	}



	packetID :=
	binary.LittleEndian.Uint16(
		data[0:2],
	)



	log.Printf(
		"CHAR RESPONSE ID=0x%04x",
		packetID,
	)





	switch packetID {



	case 0x006b:



		return decode006b(data)



	default:


		log.Printf(
			"Unknown char packet 0x%04x",
			packetID,
		)


	}



	return nil,nil

}







func decode006b(
	data []byte,
)([]Character,error){



	result :=
	make(
		[]Character,
		0,
	)



	//
	// header:
	//
	// uint16 packet
	// uint8  slots
	//


	if len(data)<3 {

		return result,nil

	}



	count :=
	int(data[2])



	log.Printf(
		"CHAR COUNT=%d",
		count,
	)





	offset:=3



	// rAthena角色结构长度
	// 不同packetver可能不同
	// 当前先按固定结构读取

	const size=106



	for i:=0;i<count;i++ {


		if offset+size>len(data){

			break

		}



		block :=
		data[offset:offset+size]




		char := Character{}



		char.ID =
		binary.LittleEndian.Uint32(
			block[0:4],
		)



		char.Level =
		binary.LittleEndian.Uint16(
			block[48:50],
		)



		char.Job =
		binary.LittleEndian.Uint16(
			block[52:54],
		)



		nameBytes :=
		block[20:44]



		for _,b:=range nameBytes{

			if b==0{

				break

			}

			char.Name += string(b)

		}



		result =
		append(
			result,
			char,
		)



		offset+=size

	}





	return result,nil

}