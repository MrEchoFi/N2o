package render

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/MrEchoFi/n2o/internal/world"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	windowWidth  int32 = 1440
	windowHeight int32 = 900
)

type loadedModel struct {
	model  rl.Model
	bounds rl.BoundingBox
}

func Open(worldPath string, w world.World) error {
	rl.InitWindow(windowWidth, windowHeight, "N2o | Raylib-Go 3D City Blockout")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	rl.DisableCursor()
	defer rl.EnableCursor()

	models, err := loadWorldModels(worldPath, w)
	if err != nil {
		return err
	}
	defer func() {
		for _, item := range models {
			rl.UnloadModel(item.model)
		}
	}()

	camera := makeCamera(w)
	mouseCaptured := true
	//game loop
	for !rl.WindowShouldClose() {
		if rl.IsKeyPressed(rl.KeyTab) {
			mouseCaptured = !mouseCaptured
			if mouseCaptured {
				rl.DisableCursor()
			} else {
				rl.EnableCursor()
			}
		}
		//if mouseCaptured {
		//rl.UpdateCamera(&camera, rl.CameraFirstPerson)

		//}
		// =========================================
		// CUSTOM CAMERA CONTROLLER
		// =========================================

		if mouseCaptured {

			// 1. Frame time
			dt := rl.GetFrameTime()

			// 2. WASD movement input
			forward := float32(0)
			right := float32(0)

			if rl.IsKeyDown(rl.KeyW) {
				forward += 1
			}

			if rl.IsKeyDown(rl.KeyS) {
				forward -= 1
			}

			if rl.IsKeyDown(rl.KeyD) {
				right += 1
			}

			if rl.IsKeyDown(rl.KeyA) {
				right -= 1
			}

			// 3. Normalize diagonal movement
			length := float32(math.Sqrt(
				float64(
					forward*forward + right*right,
				),
			))

			if length > 1 {
				forward /= length
				right /= length
			}

			// 4. Sprint system
			walkSpeed := float32(5.4)
			sprintMultiplier := float32(2.0)

			speed := walkSpeed

			if rl.IsKeyDown(rl.KeyLeftShift) ||
				rl.IsKeyDown(rl.KeyRightShift) {

				speed *= sprintMultiplier
			}

			// 5. Camera movement
			movement := rl.NewVector3(
				forward*speed*dt,
				right*speed*dt,
				0,
			)

			// 6. Mouse rotation
			mouseDelta := rl.GetMouseDelta()

			mouseSensitivity := float32(0.17)

			rotation := rl.NewVector3(
				mouseDelta.X*mouseSensitivity,
				mouseDelta.Y*mouseSensitivity,
				0,
			)

			// 7. Mouse wheel zoom
			wheel := rl.GetMouseWheelMove()

			zoom := -wheel * 4.0

			// 8. Update camera
			rl.UpdateCameraPro(
				&camera,
				movement,
				rotation,
				zoom,
			)
		}

		//Rendering starts here,
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(135, 184, 220, 255))
		rl.BeginMode3D(camera)

		drawGround(w)
		drawRoads(w)
		drawBuildings(w, models)
		rl.EndMode3D()

		drawHUD(w, mouseCaptured)
		rl.EndDrawing()
	}
	return nil
}

func makeCamera(w world.World) rl.Camera3D {
	maxExtent := float32(math.Max(float64(w.GroundSize.X), float64(w.GroundSize.Y)))
	maxHeight := float32(25)
	for _, b := range w.Buildings {
		if b.Size.Y > maxHeight {
			maxHeight = b.Size.Y
		}
	}
	return rl.NewCamera3D(
		rl.NewVector3(maxExtent*0.10, maxHeight*0.85+22, maxExtent*0.78),
		rl.NewVector3(0, maxHeight*0.20, 0),
		rl.NewVector3(0, 1, 0),
		60,
		rl.CameraPerspective,
	)
}

func loadWorldModels(worldPath string, w world.World) (map[string]loadedModel, error) {
	result := make(map[string]loadedModel)
	worldDir, err := filepath.Abs(filepath.Dir(worldPath))
	if err != nil {
		return nil, fmt.Errorf("resolve world directory: %w", err)
	}

	for _, b := range w.Buildings {
		if b.Model == "" {
			continue
		}
		modelPath := filepath.Join(worldDir, filepath.FromSlash(b.Model))
		if !world.SupportedModelExtension(strings.ToLower(filepath.Ext(modelPath))) {
			fmt.Printf("WARNING: unsupported model extension for %s (%s); showing its placeholder.\n", b.ID, modelPath)
			continue
		}
		if _, err := os.Stat(modelPath); err != nil {
			fmt.Printf("WARNING: model for %s could not be found (%s); showing its placeholder.\n", b.ID, modelPath)
			continue
		}
		model := rl.LoadModel(modelPath)
		if !rl.IsModelValid(model) {
			fmt.Printf("WARNING: model for %s could not be loaded (%s); showing its placeholder.\n", b.ID, modelPath)
			continue
		}
		result[b.ID] = loadedModel{
			model:  model,
			bounds: rl.GetModelBoundingBox(model),
		}
	}
	return result, nil
}

func drawGround(w world.World) {
	rl.DrawPlane(
		rl.NewVector3(0, -0.04, 0),
		rl.NewVector2(w.GroundSize.X, w.GroundSize.Y),
		parseColor(w.GroundColor, rl.DarkGreen),
	)
	// Faint planning grid, useful while the environment is still a blockout.
	rl.DrawGrid(80, 2)
}

func drawRoads(w world.World) {
	for _, road := range w.Roads {
		rl.DrawPlane(
			rl.NewVector3(road.Center.X, road.Center.Y, road.Center.Z),
			rl.NewVector2(road.Size.X, road.Size.Y),
			parseColor(w.RoadColor, rl.DarkGray),
		)
	}
}

func drawBuildings(w world.World, models map[string]loadedModel) {
	for _, b := range w.Buildings {
		if item, ok := models[b.ID]; ok && drawFittedModel(item, b) {
			drawBuildingBounds(b, rl.NewColor(70, 220, 190, 255))
			continue
		}

		center := rl.NewVector3(
			b.Position.X,
			b.Position.Y+b.Size.Y/2,
			b.Position.Z,
		)
		rl.DrawCube(
			center,
			b.Size.X,
			b.Size.Y,
			b.Size.Z,
			parseColor(b.PlaceholderColor, rl.Gray),
		)
		rl.DrawCubeWires(center, b.Size.X, b.Size.Y, b.Size.Z, rl.NewColor(20, 25, 30, 255))
	}
}

func drawFittedModel(item loadedModel, b world.Building) bool {
	bounds := item.bounds
	sizeX := bounds.Max.X - bounds.Min.X
	sizeY := bounds.Max.Y - bounds.Min.Y
	sizeZ := bounds.Max.Z - bounds.Min.Z
	if sizeX <= 0.0001 || sizeY <= 0.0001 || sizeZ <= 0.0001 {
		return false
	}

	// Use one uniform scale factor: the building keeps its original proportions.
	scale := minFloat(b.Size.X/sizeX, b.Size.Y/sizeY, b.Size.Z/sizeZ)
	position := rl.NewVector3(
		b.Position.X-(bounds.Min.X+bounds.Max.X)*0.5*scale,
		b.Position.Y-bounds.Min.Y*scale,
		b.Position.Z-(bounds.Min.Z+bounds.Max.Z)*0.5*scale,
	)
	rl.DrawModelEx(
		item.model,
		position,
		rl.NewVector3(0, 1, 0),
		0,
		rl.NewVector3(scale, scale, scale),
		rl.White,
	)
	return true
}

func drawBuildingBounds(b world.Building, outline rl.Color) {
	box := rl.NewBoundingBox(
		rl.NewVector3(b.Position.X-b.Size.X/2, b.Position.Y, b.Position.Z-b.Size.Z/2),
		rl.NewVector3(b.Position.X+b.Size.X/2, b.Position.Y+b.Size.Y, b.Position.Z+b.Size.Z/2),
	)
	rl.DrawBoundingBox(box, outline)
}

func drawHUD(w world.World, mouseCaptured bool) {
	rl.DrawRectangle(14, 14, 530, 94, rl.NewColor(10, 16, 24, 205))
	rl.DrawText("N2o  /  3D CITY BLOCKOUT", 28, 25, 22, rl.White)
	rl.DrawText(fmt.Sprintf("%s  |  %d building slots", w.Name, len(w.Buildings)), 28, 55, 16, rl.NewColor(200, 215, 225, 255))

	state := "MOUSE CAPTURED"
	if !mouseCaptured {
		state = "MOUSE FREE"
	}
	rl.DrawRectangle(14, 116, 530, 52, rl.NewColor(10, 16, 24, 185))
	rl.DrawText("WASD: move  |  Mouse: look  |  TAB: release/capture mouse  |  ESC: exit", 28, 131, 15, rl.White)
	rl.DrawText(state, windowWidth-210, 24, 16, rl.NewColor(110, 240, 190, 255))
	rl.DrawFPS(windowWidth-80, 52)
}

func parseColor(value string, fallback rl.Color) rl.Color {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 {
		return fallback
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(value, "%02x%02x%02x", &r, &g, &b); err != nil {
		return fallback
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func minFloat(values ...float32) float32 {
	if len(values) == 0 {
		return 1
	}
	m := values[0]
	for _, value := range values[1:] {
		if value < m {
			m = value
		}
	}
	return m
}