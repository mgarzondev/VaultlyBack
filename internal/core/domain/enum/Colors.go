package enum

type ColorSelected string

const (
	COLOR_CORAL   ColorSelected = "CORAL"
	COLOR_CYAN    ColorSelected = "CYAN"
	COLOR_EMERALD ColorSelected = "EMERALD"
	COLOR_VIOLET  ColorSelected = "VIOLET"
	COLOR_AMBER   ColorSelected = "AMBER"
)

func (c ColorSelected) IsValid() bool {
	switch c {
	case COLOR_CORAL, COLOR_CYAN, COLOR_EMERALD, COLOR_VIOLET, COLOR_AMBER:
		return true
	default:
		return false
	}
}
