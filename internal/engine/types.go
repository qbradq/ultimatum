package engine

// TexturePath Records the string path to a single texture.
type TexturePath struct {
	Path string
}

// Point Represents a single position on the 2D map.
type Point struct {
	X, Y float64
}

// TextureDef Store wall texture descriptions for top, mid, and bottom.
type TextureDef struct {
	TextureIndex int     // Store the index of the TexturePath
	XOffset      int     // Store X offset
	YOffset      int     // Store Y offset
	XScale       float64 // Store X scale
	YScale       float64 // Store Y scale
}

// Wall Represents a single interior wall.
type Wall struct {
	StartPointIndex int // Store start Point index
	EndPointIndex   int // Store end Point index

	// Texture descriptions
	Top    TextureDef
	Mid    TextureDef
	Bottom TextureDef

	// Store the index of the sector on the other side of this wall if it is a portal.
	// -1 implies no sector (solid wall)
	PortalSectorIndex int
}

// Plane Represents a floor or ceiling plane equation (ax + by + cz + d = 0, usually just height and slope).
// For 2.5D, we usually just need simple height or a standard plane eq.
// Prompt says: "Store the plane equation."
// We will store standard a, b, c, d coefficients.
type Plane struct {
	A, B, C, D float64
}

// FlatDef Store floor and ceiling texture descriptions.
type FlatDef struct {
	TextureIndex int     // Store the index of the TexturePath
	XOffset      int     // Store X offset
	YOffset      int     // Store Y offset
	XScale       float64 // Store X scale
	YScale       float64 // Store Y scale
	Rotation     float64 // Store rotation in degrees
}

// Sector Represents a single, possibly concave polygon of interior space.
type Sector struct {
	// Store an array of wall indexes that make up the polygon of the sector.
	// The walls of the polygon must wind counter-clockwise.
	WallIndices []int

	FloorSlope   Plane
	CeilingSlope Plane

	FloorTexture   FlatDef
	CeilingTexture FlatDef
}

// Thing Represents a game-defined object or actor.
type Thing struct {
	Classname  string
	X, Y       float64
	Properties map[string]string
}

// Level Top level structure containing all lists.
type Level struct {
	Textures []TexturePath
	Points   []Point
	Walls    []Wall
	Sectors  []Sector
	Things   []Thing
}
