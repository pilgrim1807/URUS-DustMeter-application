package hub

// Flags ...
type Flags uint8

// HasExternalPower ...
func (f Flags) HasExternalPower() bool {
	return f.isBitsSet(0b001)
}

// IsCharging ...
func (f Flags) IsCharging() bool {
	return f.isBitsSet(0b010)
}

// LowChargeLevel ...
func (f Flags) LowChargeLevel() bool {
	return f.isBitsSet(0b100)
}

func (f Flags) isBitsSet(bits uint8) bool {
	return (uint8(f) & bits) != 0
}
