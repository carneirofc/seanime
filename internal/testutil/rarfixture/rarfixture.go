package rarfixture

import (
	"encoding/binary"
	"hash/crc32"
)

const (
	signature = "Rar!\x1a\x07\x01\x00"

	mainHeader = 1
	fileHeader = 2
	endHeader  = 5

	headerHasData       = 0x02
	fileHasChecksum     = 0x04
	fileSizeUndeclared  = 0x08
	hostUnix            = 1
	regularFileMode     = 0o100644
	storedWithoutSolid  = 0
	noArchiveProperties = 0
)

type File struct {
	Name string
	Body string
}

func StoredWithUndeclaredSizes(files ...File) []byte {
	archive := []byte(signature)
	archive = append(archive, block(mainHeader, 0, varints(noArchiveProperties))...)
	for _, file := range files {
		archive = append(archive, block(fileHeader, headerHasData, fileFields(file))...)
		archive = append(archive, file.Body...)
	}
	return append(archive, block(endHeader, 0, varints(noArchiveProperties))...)
}

func fileFields(file File) []byte {
	fields := varints(uint64(len(file.Body)), fileHasChecksum|fileSizeUndeclared, 0, regularFileMode)
	fields = binary.LittleEndian.AppendUint32(fields, crc32.ChecksumIEEE([]byte(file.Body)))
	fields = append(fields, varints(storedWithoutSolid, hostUnix, uint64(len(file.Name)))...)
	return append(fields, file.Name...)
}

func block(kind, flags uint64, fields []byte) []byte {
	header := append(varints(kind, flags), fields...)
	sized := append(varints(uint64(len(header))), header...)
	return append(binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(sized)), sized...)
}

func varints(values ...uint64) []byte {
	var encoded []byte
	for _, value := range values {
		encoded = binary.AppendUvarint(encoded, value)
	}
	return encoded
}
