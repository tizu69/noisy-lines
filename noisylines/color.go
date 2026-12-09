package noisylines

import (
	"bytes"
	"fmt"
)

// Color is an RGBA color, equivalent to color.RGBA, with marshaling support.
type Color struct {
	R, G, B, A uint8
}

func (c Color) RGBA() (r, g, b, a uint32) {
	r = uint32(c.R)
	r |= r << 8
	g = uint32(c.G)
	g |= g << 8
	b = uint32(c.B)
	b |= b << 8
	a = uint32(c.A)
	a |= a << 8
	return
}

func (c *Color) UnmarshalText(text []byte) error {
	text = bytes.TrimPrefix(bytes.TrimSpace(text), []byte("#"))
	text = bytes.TrimPrefix(text, []byte("0x"))

	var err error
	switch len(text) {
	case 6:
		_, err = fmt.Sscanf(string(text), "%02x%02x%02x", &c.R, &c.G, &c.B)
		c.A = 0xff
	case 8:
		_, err = fmt.Sscanf(string(text), "%02x%02x%02x%02x", &c.R, &c.G, &c.B, &c.A)
	default:
		err = fmt.Errorf("invalid length %d", len(text))
	}
	if err != nil {
		return fmt.Errorf("cannot parse color %q: %v", "#"+string(text), err)
	}
	return err
}

func (c Color) MarshalText() ([]byte, error) {
	return fmt.Appendf(nil, "#%02x%02x%02x%02x", c.R, c.G, c.B, c.A), nil
}
