package ro


import (
	"encoding/binary"
)



func ReadUint16(
	data []byte,
	offset int,
) uint16 {


	return binary.LittleEndian.Uint16(
		data[offset:offset+2],
	)

}




func ReadUint32(
	data []byte,
	offset int,
) uint32 {


	return binary.LittleEndian.Uint32(
		data[offset:offset+4],
	)

}




func ReadString(
	data []byte,
	offset int,
	length int,
) string {


	raw :=
	data[offset:offset+length]



	for i,v :=
	range raw {


		if v==0 {

			raw =
			raw[:i]

			break
		}

	}



	return string(raw)

}