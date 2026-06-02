package canon

// TransformBits packs every (layer, transform) pair into one value, so a single
// star can carry, e.g., a natal Hóa Lộc AND an annual Hóa Quyền at once, each
// distinguishable. Bit index = layer*TransformCount + transform.
type TransformBits uint32

// TransformBit returns the single bit for one (layer, transform) pair.
func TransformBit(layer SourceLayer, t Transform) TransformBits {
	return TransformBits(1) << (uint(layer)*uint(TransformCount) + uint(t))
}

// Set returns a copy with the (layer, transform) bit set.
func (b TransformBits) Set(layer SourceLayer, t Transform) TransformBits {
	return b | TransformBit(layer, t)
}

// Has reports whether the (layer, transform) bit is set.
func (b TransformBits) Has(layer SourceLayer, t Transform) bool {
	return b&TransformBit(layer, t) != 0
}
