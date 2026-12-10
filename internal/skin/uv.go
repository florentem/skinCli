package skin

import "github.com/florentem/skinCli/internal/model"

// Yaw represents horizontal camera orientation around the character.
type Yaw int

const (
	YawFront Yaw = iota
	YawRight
	YawBack
	YawLeft
)

// Label returns an English label for the horizontal orientation.
func (y Yaw) Label() string {
	switch y {
	case YawFront:
		return "FRONT"
	case YawRight:
		return "RIGHT"
	case YawBack:
		return "BACK"
	case YawLeft:
		return "LEFT"
	default:
		return ""
	}
}

// ShortLabel returns a 1-letter label for the cube side face.
func (y Yaw) ShortLabel() string {
	switch y {
	case YawFront:
		return "F"
	case YawRight:
		return "R"
	case YawBack:
		return "B"
	case YawLeft:
		return "L"
	default:
		return " "
	}
}

// Next rotates clockwise: Front -> Right -> Back -> Left.
func (y Yaw) Next() Yaw {
	return (y + 1) % 4
}

// Prev rotates counter-clockwise: Front -> Left -> Back -> Right.
func (y Yaw) Prev() Yaw {
	return (y + 3) % 4
}

// Pitch represents vertical tilt: Top (head), Horizon (sides), Bottom (feet).
type Pitch int

const (
	PitchBottom Pitch = -1
	PitchLevel  Pitch = 0
	PitchTop    Pitch = 1
)

// View describes any of the 6 orthographic faces with horizontal orientation.
type View struct {
	Yaw   Yaw
	Pitch Pitch
}

type rect struct {
	x, y, w, h   int
	flipX, flipY bool
}

type partFaces struct {
	front, right, back, left, top, bottom rect
}

func boxFaces(u, v, w, h, d int) partFaces {
	return partFaces{
		top:    rect{x: u + d, y: v, w: w, h: d},
		bottom: rect{x: u + d + w, y: v, w: w, h: d, flipY: true},
		right:  rect{x: u, y: v + d, w: d, h: h},
		front:  rect{x: u + d, y: v + d, w: w, h: h},
		left:   rect{x: u + d + w, y: v + d, w: d, h: h},
		back:   rect{x: u + 2*d + w, y: v + d, w: w, h: h},
	}
}

func mirrorFaces(f partFaces) partFaces {
	flip := func(r rect) rect {
		r.flipX = !r.flipX
		return r
	}
	return partFaces{
		top:    flip(f.top),
		bottom: flip(f.bottom),
		front:  flip(f.front),
		back:   flip(f.back),
		left:   flip(f.right),
		right:  flip(f.left),
	}
}

func (f partFaces) forYaw(y Yaw) rect {
	switch y {
	case YawFront:
		return f.front
	case YawRight:
		return f.right
	case YawBack:
		return f.back
	case YawLeft:
		return f.left
	default:
		return f.front
	}
}

type skinUV struct {
	armWidth int

	headBase, headOverlay         partFaces
	torsoBase, torsoOverlay       partFaces
	rightArmBase, rightArmOverlay partFaces
	leftArmBase, leftArmOverlay   partFaces
	rightLegBase, rightLegOverlay partFaces
	leftLegBase, leftLegOverlay   partFaces
}

func newSkinUV(skinModel model.SkinModel, legacy bool) skinUV {
	armW := 4
	if skinModel == model.ModelSlim {
		armW = 3
	}

	uv := skinUV{
		armWidth:     armW,
		headBase:     boxFaces(0, 0, 8, 8, 8),
		headOverlay:  boxFaces(32, 0, 8, 8, 8),
		torsoBase:    boxFaces(16, 16, 8, 12, 4),
		rightArmBase: boxFaces(40, 16, armW, 12, 4),
		rightLegBase: boxFaces(0, 16, 4, 12, 4),
	}

	if legacy {
		uv.leftArmBase = mirrorFaces(uv.rightArmBase)
		uv.leftLegBase = mirrorFaces(uv.rightLegBase)
	} else {
		uv.torsoOverlay = boxFaces(16, 32, 8, 12, 4)
		uv.rightArmOverlay = boxFaces(40, 32, armW, 12, 4)
		uv.leftArmBase = boxFaces(32, 48, armW, 12, 4)
		uv.leftArmOverlay = boxFaces(48, 48, armW, 12, 4)
		uv.rightLegOverlay = boxFaces(0, 32, 4, 12, 4)
		uv.leftLegBase = boxFaces(16, 48, 4, 12, 4)
		uv.leftLegOverlay = boxFaces(0, 48, 4, 12, 4)
	}

	return uv
}
