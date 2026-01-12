package engine

import (
	"bytes"
	"reflect"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	original := &Level{
		Textures: []TexturePath{
			{Path: "tex1.png"},
			{Path: "tex2.png"},
		},
		Points: []Point{
			{X: 0, Y: 0},
			{X: 10, Y: 20},
		},
		Walls: []Wall{
			{
				StartPointIndex:   0,
				EndPointIndex:     1,
				Top:               TextureDef{TextureIndex: 0, XOffset: 1, YOffset: 2, XScale: 1.0, YScale: 1.0},
				Mid:               TextureDef{TextureIndex: 1, XOffset: 3, YOffset: 4, XScale: 0.5, YScale: 0.5},
				Bottom:            TextureDef{TextureIndex: -1, XOffset: 0, YOffset: 0, XScale: 0.0, YScale: 0.0},
				PortalSectorIndex: -1,
			},
		},
		Sectors: []Sector{
			{
				WallIndices:    []int{0},
				FloorSlope:     Plane{A: 0, B: 0, C: 1, D: 0},
				CeilingSlope:   Plane{A: 0, B: 0, C: 1, D: 10},
				FloorTexture:   FlatDef{TextureIndex: 0, XOffset: 0, YOffset: 0, XScale: 1, YScale: 1, Rotation: 0},
				CeilingTexture: FlatDef{TextureIndex: 1, XOffset: 0, YOffset: 0, XScale: 1, YScale: 1, Rotation: 45},
			},
		},
		Things: []Thing{
			{
				Classname:  "PlayerStart",
				X:          5,
				Y:          5,
				Properties: map[string]string{"angle": "90", "team": "blue"},
			},
		},
	}

	buf := new(bytes.Buffer)
	if err := original.Save(buf); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// For debugging, print the buffer content
	t.Logf("Saved Content:\n%s", buf.String())

	loaded, err := Load(buf)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if reflect.DeepEqual(original, loaded) {
		t.Log("Round trip successful")
	} else {
		// Just a simple deep equal check for now.
		// If it fails, we might want to check individual fields.
		// Since maps are unordered, DeepEqual should handle it, but keep an eye on it.
		t.Errorf("Loaded structure does not match original.\nOriginal: %+v\nLoaded:   %+v", original, loaded)
	}
}
