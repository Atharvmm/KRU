package storage

import "bytes"

func sniffMatches(contentType string, header []byte) bool {
	switch canonicalType(contentType) {
	case "image/jpeg":
		return len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF
	case "image/png":
		sig := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
		return len(header) >= len(sig) && bytes.Equal(header[:len(sig)], sig)
	case "image/webp":
		return len(header) >= 12 && string(header[0:4]) == "RIFF" && string(header[8:12]) == "WEBP"
	case "application/pdf":
		return len(header) >= 4 && string(header[:4]) == "%PDF"
	default:
		return false
	}
}
