package bitmon

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"strings"
	"time"
)

var (
	ErrInvalidPacketSize   = errors.New("bitmon: invalid binary packet size (must be exactly 64 bytes)")
	ErrInvalidMagicBytes   = errors.New("bitmon: invalid magic bytes (expected 'BM')")
	ErrUnsupportedVersion  = errors.New("bitmon: unsupported protocol version")
	ErrChecksumMismatch    = errors.New("bitmon: checksum CRC32 mismatch (corrupted or tampered payload)")
)

// Encode serializa a entidade Bitmon para o pacote binário exato de 64 bytes
func (b *Bitmon) Encode() ([]byte, error) {
	buf := make([]byte, BinaryPacketSize)

	// [0..1] Magic Bytes "BM"
	buf[0] = MagicByte0
	buf[1] = MagicByte1

	// [2] Versão do Protocolo
	buf[2] = ProtocolVersion

	// [3] ID da Espécie
	buf[3] = byte(b.SpeciesID)

	// [4..19] Nome (16 bytes preenchidos com zeros)
	nameBytes := []byte(b.Name)
	if len(nameBytes) > MaxNameLength {
		nameBytes = nameBytes[:MaxNameLength]
	}
	copy(buf[4:20], nameBytes)

	// [20..23] XP (uint32 big-endian)
	binary.BigEndian.PutUint32(buf[20:24], b.XP)

	// [24] Level
	buf[24] = b.Level

	// [25] Hunger
	buf[25] = b.Hunger

	// [26] Energy
	buf[26] = b.Energy

	// [27] Happiness
	buf[27] = b.Happiness

	// [28] Health Status
	buf[28] = byte(b.Health)

	// [29] Branch ID
	buf[29] = b.BranchID

	// [30..33] Generation (uint32 big-endian)
	binary.BigEndian.PutUint32(buf[30:34], b.Generation)

	// [34..41] Birth Timestamp (uint64 big-endian)
	binary.BigEndian.PutUint64(buf[34:42], uint64(b.BirthTime.Unix()))

	// [42..49] Last Care Timestamp (uint64 big-endian)
	binary.BigEndian.PutUint64(buf[42:50], uint64(b.LastCareTime.Unix()))

	// [50..59] Genesis DNA (10 bytes)
	copy(buf[50:60], b.GenesisDNA[:])

	// [60..63] CRC32 Checksum sobre os primeiros 60 bytes
	checksum := crc32.ChecksumIEEE(buf[:60])
	binary.BigEndian.PutUint32(buf[60:64], checksum)

	return buf, nil
}

// Decode reconstrói um Bitmon a partir de um slice de 64 bytes
func Decode(data []byte) (*Bitmon, error) {
	if len(data) != BinaryPacketSize {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidPacketSize, len(data))
	}

	// 1. Valida Magic Bytes "BM"
	if data[0] != MagicByte0 || data[1] != MagicByte1 {
		return nil, ErrInvalidMagicBytes
	}

	// 2. Valida Versão do Protocolo
	if data[2] != ProtocolVersion {
		return nil, fmt.Errorf("%w: version %d", ErrUnsupportedVersion, data[2])
	}

	// 3. Valida Checksum CRC32
	expectedChecksum := binary.BigEndian.Uint32(data[60:64])
	actualChecksum := crc32.ChecksumIEEE(data[:60])
	if actualChecksum != expectedChecksum {
		return nil, fmt.Errorf("%w: expected 0x%08X, calculated 0x%08X", ErrChecksumMismatch, expectedChecksum, actualChecksum)
	}

	// 4. Extrai Nome (remove bytes nulos à direita)
	nameBytes := data[4:20]
	name := strings.TrimRight(string(nameBytes), "\x00")

	// 5. Extrai Timestamps
	birthUnix := int64(binary.BigEndian.Uint64(data[34:42]))
	lastCareUnix := int64(binary.BigEndian.Uint64(data[42:50]))

	var dna [10]byte
	copy(dna[:], data[50:60])

	b := &Bitmon{
		SpeciesID:    SpeciesID(data[3]),
		Name:         name,
		XP:           binary.BigEndian.Uint32(data[20:24]),
		Level:        data[24],
		Hunger:       data[25],
		Energy:       data[26],
		Happiness:    data[27],
		Health:       HealthStatus(data[28]),
		BranchID:     data[29],
		Generation:   binary.BigEndian.Uint32(data[30:34]),
		BirthTime:    time.Unix(birthUnix, 0).UTC(),
		LastCareTime: time.Unix(lastCareUnix, 0).UTC(),
		GenesisDNA:   dna,
	}

	return b, nil
}
