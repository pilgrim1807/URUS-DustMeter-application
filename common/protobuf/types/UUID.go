package types

import (
	"github.com/google/uuid"
)

// MapUUID allows to convert uuid.UUID type to protobuf UUID
func MapUUID(u uuid.UUID) *UUID {
	var pbu UUID
	pbu.Value = u.String()
	return &pbu
}

// UnmapUUID allows to convert protobuf UUID type to uuid.UUID
func UnmapUUID(u *UUID) (uuid.UUID, error) {
	return uuid.Parse(u.GetValue())
}
