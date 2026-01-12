package engine

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Save writes the Level to the writer in a human-readable text format.
func (l *Level) Save(w io.Writer) error {
	cw := &checkWriter{w: w}

	// TEXTURES
	cw.printf("TEXTURES %d\n", len(l.Textures))
	for _, t := range l.Textures {
		cw.printf("%q\n", t.Path)
	}

	// POINTS
	cw.printf("POINTS %d\n", len(l.Points))
	for _, p := range l.Points {
		cw.printf("%f %f\n", p.X, p.Y)
	}

	// WALLS
	cw.printf("WALLS %d\n", len(l.Walls))
	for _, wal := range l.Walls {
		cw.printf("%d %d ", wal.StartPointIndex, wal.EndPointIndex)
		// Top
		writeTextureDef(cw, wal.Top)
		// Mid
		writeTextureDef(cw, wal.Mid)
		// Bottom
		writeTextureDef(cw, wal.Bottom)
		cw.printf("%d\n", wal.PortalSectorIndex)
	}

	// SECTORS
	cw.printf("SECTORS %d\n", len(l.Sectors))
	for _, s := range l.Sectors {
		cw.printf("%d", len(s.WallIndices))
		for _, widx := range s.WallIndices {
			cw.printf(" %d", widx)
		}
		cw.printf("\n")
		// Floor Slope
		cw.printf("%f %f %f %f\n", s.FloorSlope.A, s.FloorSlope.B, s.FloorSlope.C, s.FloorSlope.D)
		// Ceiling Slope
		cw.printf("%f %f %f %f\n", s.CeilingSlope.A, s.CeilingSlope.B, s.CeilingSlope.C, s.CeilingSlope.D)
		// Floor Tex
		writeFlatDef(cw, s.FloorTexture)
		cw.printf("\n")
		// Ceiling Tex
		writeFlatDef(cw, s.CeilingTexture)
		cw.printf("\n")
	}

	// THINGS
	cw.printf("THINGS %d\n", len(l.Things))
	for _, t := range l.Things {
		cw.printf("%q %f %f %d", t.Classname, t.X, t.Y, len(t.Properties))
		for k, v := range t.Properties {
			cw.printf(" %q %q", k, v)
		}
		cw.printf("\n")
	}

	return cw.err
}

func writeTextureDef(cw *checkWriter, td TextureDef) {
	cw.printf("%d %d %d %f %f ", td.TextureIndex, td.XOffset, td.YOffset, td.XScale, td.YScale)
}

func writeFlatDef(cw *checkWriter, fd FlatDef) {
	cw.printf("%d %d %d %f %f %f", fd.TextureIndex, fd.XOffset, fd.YOffset, fd.XScale, fd.YScale, fd.Rotation)
}

type checkWriter struct {
	w   io.Writer
	err error
}

func (c *checkWriter) printf(format string, args ...interface{}) {
	if c.err != nil {
		return
	}
	_, c.err = fmt.Fprintf(c.w, format, args...)
}

// Load reads a Level from the reader.
func Load(r io.Reader) (*Level, error) {
	l := &Level{}
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)

	nextToken := func() (string, error) {
		if !sc.Scan() {
			if sc.Err() != nil {
				return "", sc.Err()
			}
			return "", io.EOF
		}
		return sc.Text(), nil
	}

	mustToken := func(what string) (string, error) {
		t, err := nextToken()
		if err != nil {
			return "", fmt.Errorf("unexpected EOF reading %s", what)
		}
		return t, nil
	}

	parseInt := func(what string) (int, error) {
		t, err := mustToken(what)
		if err != nil {
			return 0, err
		}
		return strconv.Atoi(t)
	}

	parseFloat := func(what string) (float64, error) {
		t, err := mustToken(what)
		if err != nil {
			return 0, err
		}
		return strconv.ParseFloat(t, 64)
	}

	parseString := func(what string) (string, error) {
		t, err := mustToken(what)
		if err != nil {
			return "", err
		}
		// Unquote if it's quoted
		if strings.HasPrefix(t, "\"") {
			return strconv.Unquote(t)
		}
		return t, nil
	}

	// TEXTURES
	section, err := mustToken("TEXTURES header")
	if err != nil || section != "TEXTURES" {
		return nil, fmt.Errorf("expected TEXTURES section, got %q", section)
	}
	count, err := parseInt("TEXTURES count")
	if err != nil {
		return nil, err
	}
	l.Textures = make([]TexturePath, count)
	for i := 0; i < count; i++ {
		p, err := parseString("TexturePath")
		if err != nil {
			return nil, err
		}
		l.Textures[i] = TexturePath{Path: p}
	}

	// POINTS
	section, err = mustToken("POINTS header")
	if err != nil || section != "POINTS" {
		return nil, fmt.Errorf("expected POINTS section, got %q", section)
	}
	count, err = parseInt("POINTS count")
	if err != nil {
		return nil, err
	}
	l.Points = make([]Point, count)
	for i := 0; i < count; i++ {
		x, err := parseFloat("Point X")
		if err != nil {
			return nil, err
		}
		y, err := parseFloat("Point Y")
		if err != nil {
			return nil, err
		}
		l.Points[i] = Point{X: x, Y: y}
	}

	// WALLS
	section, err = mustToken("WALLS header")
	if err != nil || section != "WALLS" {
		return nil, fmt.Errorf("expected WALLS section, got %q", section)
	}
	count, err = parseInt("WALLS count")
	if err != nil {
		return nil, err
	}
	l.Walls = make([]Wall, count)
	for i := 0; i < count; i++ {
		w := Wall{}
		w.StartPointIndex, err = parseInt("StartPointIndex")
		if err != nil {
			return nil, err
		}
		w.EndPointIndex, err = parseInt("EndPointIndex")
		if err != nil {
			return nil, err
		}

		readTexDef := func() (TextureDef, error) {
			td := TextureDef{}
			var e error
			td.TextureIndex, e = parseInt("TexIndex")
			if e != nil {
				return td, e
			}
			td.XOffset, e = parseInt("XOff")
			if e != nil {
				return td, e
			}
			td.YOffset, e = parseInt("YOff")
			if e != nil {
				return td, e
			}
			td.XScale, e = parseFloat("XScale")
			if e != nil {
				return td, e
			}
			td.YScale, e = parseFloat("YScale")
			if e != nil {
				return td, e
			}
			return td, nil
		}

		w.Top, err = readTexDef()
		if err != nil {
			return nil, err
		}
		w.Mid, err = readTexDef()
		if err != nil {
			return nil, err
		}
		w.Bottom, err = readTexDef()
		if err != nil {
			return nil, err
		}

		w.PortalSectorIndex, err = parseInt("PortalSectorIndex")
		if err != nil {
			return nil, err
		}
		l.Walls[i] = w
	}

	// SECTORS
	section, err = mustToken("SECTORS header")
	if err != nil || section != "SECTORS" {
		return nil, fmt.Errorf("expected SECTORS section, got %q", section)
	}
	count, err = parseInt("SECTORS count")
	if err != nil {
		return nil, err
	}
	l.Sectors = make([]Sector, count)
	for i := 0; i < count; i++ {
		s := Sector{}
		wc, err := parseInt("WallIndices count")
		if err != nil {
			return nil, err
		}
		s.WallIndices = make([]int, wc)
		for k := 0; k < wc; k++ {
			s.WallIndices[k], err = parseInt("WallIndex")
			if err != nil {
				return nil, err
			}
		}

		// Floor Slope
		s.FloorSlope.A, err = parseFloat("Floor A")
		if err != nil {
			return nil, err
		}
		s.FloorSlope.B, err = parseFloat("Floor B")
		if err != nil {
			return nil, err
		}
		s.FloorSlope.C, err = parseFloat("Floor C")
		if err != nil {
			return nil, err
		}
		s.FloorSlope.D, err = parseFloat("Floor D")
		if err != nil {
			return nil, err
		}

		// Ceiling Slope
		s.CeilingSlope.A, err = parseFloat("Ceiling A")
		if err != nil {
			return nil, err
		}
		s.CeilingSlope.B, err = parseFloat("Ceiling B")
		if err != nil {
			return nil, err
		}
		s.CeilingSlope.C, err = parseFloat("Ceiling C")
		if err != nil {
			return nil, err
		}
		s.CeilingSlope.D, err = parseFloat("Ceiling D")
		if err != nil {
			return nil, err
		}

		readFlatDef := func() (FlatDef, error) {
			fd := FlatDef{}
			var e error
			fd.TextureIndex, e = parseInt("TexIndex")
			if e != nil {
				return fd, e
			}
			fd.XOffset, e = parseInt("XOff")
			if e != nil {
				return fd, e
			}
			fd.YOffset, e = parseInt("YOff")
			if e != nil {
				return fd, e
			}
			fd.XScale, e = parseFloat("XScale")
			if e != nil {
				return fd, e
			}
			fd.YScale, e = parseFloat("YScale")
			if e != nil {
				return fd, e
			}
			fd.Rotation, e = parseFloat("Rotation")
			if e != nil {
				return fd, e
			}
			return fd, nil
		}

		s.FloorTexture, err = readFlatDef()
		if err != nil {
			return nil, err
		}
		s.CeilingTexture, err = readFlatDef()
		if err != nil {
			return nil, err
		}

		l.Sectors[i] = s
	}

	// THINGS
	section, err = mustToken("THINGS header")
	if err != nil || section != "THINGS" {
		return nil, fmt.Errorf("expected THINGS section, got %q", section)
	}
	count, err = parseInt("THINGS count")
	if err != nil {
		return nil, err
	}
	l.Things = make([]Thing, count)
	for i := 0; i < count; i++ {
		t := Thing{}
		t.Classname, err = parseString("Classname")
		if err != nil {
			return nil, err
		}
		t.X, err = parseFloat("Thing X")
		if err != nil {
			return nil, err
		}
		t.Y, err = parseFloat("Thing Y")
		if err != nil {
			return nil, err
		}
		pc, err := parseInt("Prop count")
		if err != nil {
			return nil, err
		}
		t.Properties = make(map[string]string)
		for k := 0; k < pc; k++ {
			key, err := parseString("Prop Key")
			if err != nil {
				return nil, err
			}
			val, err := parseString("Prop Val")
			if err != nil {
				return nil, err
			}
			t.Properties[key] = val
		}
		l.Things[i] = t
	}

	return l, nil
}
