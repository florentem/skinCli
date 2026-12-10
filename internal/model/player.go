package model

import (
	"image"
	"time"
)

// SkinModel represents the player's arm width variant.
type SkinModel string

const (
	ModelClassic SkinModel = "classic"
	ModelSlim    SkinModel = "slim"
)

// NameEntry represents a single record in a player's username history.
type NameEntry struct {
	Name      string
	ChangedAt *time.Time
	Accurate  bool
}

// Player holds the resolved Minecraft profile, skin texture, and name history.
type Player struct {
	UUID        string
	DisplayUUID string
	Username    string
	Model       SkinModel
	Skin        image.Image
	Cape        image.Image
	History     []NameEntry
	HistoryNote string
}
