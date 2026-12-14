package world

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

const CurrentVersion = 1

// Vec3 is a JSON-friendly 3D vector. Building Position is the centre of its base.
type Vec3 struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z"`
}

type Vec2 struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type Road struct {
	Center Vec3 `json:"center"`
	Size   Vec2 `json:"size"`
}

type Building struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Position         Vec3   `json:"position"`
	Size             Vec3   `json:"size"`
	PlaceholderColor string `json:"placeholder_color"`
	Model            string `json:"model,omitempty"`
}

type World struct {
	Version     int        `json:"version"`
	Name        string     `json:"name"`
	GroundSize  Vec2       `json:"ground_size"`
	GroundColor string     `json:"ground_color"`
	RoadColor   string     `json:"road_color"`
	Roads       []Road     `json:"roads"`
	Buildings   []Building `json:"buildings"`
}

type GenerateOptions struct {
	Name      string
	Rows      int
	Cols      int
	Spacing   float32
	RoadWidth float32
	Seed      int64
}

func Generate(opts GenerateOptions) World {
	rng := rand.New(rand.NewSource(opts.Seed))
	palette := []string{"#66758A", "#7B7770", "#596B73", "#786B62", "#65736A", "#6A6880"}

	mapWidth := float32(opts.Cols)*opts.Spacing + opts.Spacing
	mapDepth := float32(opts.Rows)*opts.Spacing + opts.Spacing

	w := World{
		Version:     CurrentVersion,
		Name:        opts.Name,
		GroundSize:  Vec2{X: mapWidth + 30, Y: mapDepth + 30},
		GroundColor: "#34443D",
		RoadColor:   "#30343A",
		Roads:       make([]Road, 0, opts.Rows+opts.Cols-2),
		Buildings:   make([]Building, 0, opts.Rows*opts.Cols),
	}

	startX := -float32(opts.Cols-1) * opts.Spacing / 2
	startZ := -float32(opts.Rows-1) * opts.Spacing / 2

	// Horizontal[-] roads run along X, between adjacent building rows.
	for r := 0; r < opts.Rows-1; r++ {
		z := startZ + (float32(r)+0.5)*opts.Spacing
		w.Roads = append(w.Roads, Road{
			Center: Vec3{X: 0, Y: 0.025, Z: z},
			Size:   Vec2{X: mapWidth, Y: opts.RoadWidth},
		})
	}
	// Vertical[|] roads run along Z, between adjacent building columns.
	for c := 0; c < opts.Cols-1; c++ {
		x := startX + (float32(c)+0.5)*opts.Spacing
		w.Roads = append(w.Roads, Road{
			Center: Vec3{X: x, Y: 0.026, Z: 0},
			Size:   Vec2{X: opts.RoadWidth, Y: mapDepth},
		})
	}

	index := 1
	//like 2D array algorithm or like matrix algorithm
	for row := 0; row < opts.Rows; row++ {
		for col := 0; col < opts.Cols; col++ {
			x := startX + float32(col)*opts.Spacing
			z := startZ + float32(row)*opts.Spacing

			width := 13 + rng.Float32()*4.5
			depth := 13 + rng.Float32()*4.5
			height := 12 + rng.Float32()*34

			w.Buildings = append(w.Buildings, Building{
				ID:               fmt.Sprintf("BLD-%03d", index),
				Name:             fmt.Sprintf("Building %03d", index),
				Position:         Vec3{X: x, Y: 0, Z: z},
				Size:             Vec3{X: width, Y: height, Z: depth},
				PlaceholderColor: palette[rng.Intn(len(palette))],
			})
			index++
		}
	}
	return w
}

func Save(path string, w World) error {
	if err := Validate(w); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create world directory: %w", err)
	}

	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return fmt.Errorf("encode world JSON: %w", err)
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temporary world file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace world file: %w", err)
	}
	return nil
}

func Load(path string) (World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return World{}, fmt.Errorf("read world file: %w", err)
	}
	var w World
	if err := json.Unmarshal(data, &w); err != nil {
		return World{}, fmt.Errorf("parse world JSON: %w", err)
	}
	if err := Validate(w); err != nil {
		return World{}, err
	}
	return w, nil
}

func Validate(w World) error {
	if w.Version != CurrentVersion {
		return fmt.Errorf("unsupported world version %d (expected %d)", w.Version, CurrentVersion)
	}
	if len(w.Buildings) == 0 {
		return fmt.Errorf("world contains no buildings")
	}
	seen := make(map[string]struct{}, len(w.Buildings))
	for _, b := range w.Buildings {
		if b.ID == "" {
			return fmt.Errorf("a building has an empty ID")
		}
		if _, ok := seen[b.ID]; ok {
			return fmt.Errorf("duplicate building ID %q", b.ID)
		}
		seen[b.ID] = struct{}{}
		if b.Size.X <= 0 || b.Size.Y <= 0 || b.Size.Z <= 0 {
			return fmt.Errorf("building %s has a non-positive size", b.ID)
		}
	}
	return nil
}

func SupportedModelExtension(ext string) bool {
	switch ext {
	case ".glb", ".gltf", ".obj", ".iqm", ".vox", ".m3d":
		return true
	default:
		return false
	}
}