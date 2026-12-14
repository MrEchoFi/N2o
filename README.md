# N2o

> **Shape the world. Replace the blocks. Build beyond.**
>
> A developer-first 3D world blockout tool built with Go, Cobra, and Raylib-Go.

N2o helps developers create a 3D environment layout quickly, before every building, structure, or map asset is ready. It generates a city-style blockout made from editable building placeholders, saves the layout as JSON, and lets you assign real 3D models to individual building slots by ID.

The command-line interface is **`nos`**.

[Getting started](#getting-started) · [Installation](#installation) · [Usage](#usage) · [Roadmap](ROADMAP.md) · [Contributing](CONTRIBUTING.md) · [Community](COMMUNITY.md)

---

## Why N2o?

Early environment production often gets slowed down by repetitive setup work: placing rough building volumes, agreeing on scale and layout, and repeatedly replacing temporary geometry as final assets become available.

N2o is intended to make that early stage more structured and repeatable:

- **Create a starting world quickly.** Generate a grid-based city layout with roads and building placeholders.
- **Keep layout data editable.** Store world geometry and building metadata in a readable JSON file.
- **Replace assets by identity.** Assign a GLB/GLTF or another supported model to a building ID without rebuilding the whole layout.
- **Preview in 3D.** Inspect the generated environment through a Raylib-Go window.
- **Automate from the terminal.** Use the `nos` CLI in scripts and development workflows.

### The value for developers and teams

For indie developers, level designers, and small studios, N2o aims to reduce time spent on repetitive greyboxing and make early layout decisions easier to share. For larger teams, its JSON-backed world description can provide a lightweight starting point for discussing building placement, rough scale, and asset integration before a more advanced production pipeline is connected.

N2o does **not** replace a full game engine, DCC tool, or AAA rendering pipeline. It is a focused blockout and placeholder-to-model workflow that can grow into a broader world-authoring tool.

## Current capabilities

- Generate a grid-based 3D city blockout.
- Create uniquely identified building placeholders such as `BLD-001`.
- Generate simple road strips and a ground plane.
- Save and load world data as JSON.
- Edit building names, positions, dimensions, and placeholder colors in JSON.
- Replace a placeholder with a model by building ID.
- Fit a loaded model uniformly inside its placeholder bounds, preserving its proportions.
- Preview the world with a first-person-style camera.
- Use `WASD` to move, the mouse to look, `TAB` to capture/release the mouse, and `ESC` to close the preview.

> **Scope note:** The current renderer is a blockout/preview renderer, not an AAA renderer. Features such as PBR materials, production lighting and shadows, collision/physics, LOD, occlusion culling, world streaming, editor selection, and large-world optimization are future development areas—not current guarantees.

## Getting started

### 1. Requirements

- Go **1.23 or newer**.
- Git.
- A C/C++ build toolchain and the graphics/window-system development libraries required by Raylib-Go on your operating system.
- A desktop session capable of opening a graphical window for the 3D preview.

N2o uses Go modules to manage its Go dependencies. You do not need to install `cobra-cli` just to build or run N2o; `cobra-cli` is a code generator used when developing new Cobra commands.

### 2. Install system dependencies

#### Arch Linux / Omarchy

The following is a practical starting point for an Arch-based development machine:

```bash
sudo pacman -S --needed \
  go git base-devel mesa pkgconf \
  libx11 libxi libxcursor libxrandr libxinerama \
  libxkbcommon wayland
```

Raylib-Go's native build requirements can vary with the selected backend and system configuration. When a build reports a missing library or header, consult the [Raylib-Go project documentation](https://github.com/gen2brain/raylib-go) for the backend you are using.

#### Other operating systems

Install Go and Git, then install the native compiler and graphics/window-system dependencies required by the Raylib-Go backend on your platform. See the [Raylib-Go repository](https://github.com/gen2brain/raylib-go) for platform-specific notes.

### 3. Clone N2o

Replace the repository URL below with the canonical URL for your N2o repository:

```bash
git clone https://github.com/<YOUR_GITHUB_USERNAME>/N2o.git
cd N2o
```

### 4. Download dependencies

```bash
go mod download
go mod tidy
```

### 5. Build the CLI

```bash
go build -o nos .
```

### 6. Check that it works

```bash
./nos --help
./nos create --help
./nos replace --help
```

You should see the root help and the available `create` and `replace` commands.

## Usage

### Command 1: Create a world

Generate a 6 × 6 city layout with 36 building placeholders:

```bash
./nos create \
  --out assets/world.json \
  --name "Neon District" \
  --rows 6 \
  --cols 6 \
  --spacing 30 \
  --road-width 9 \
  --seed 42
```

By default, N2o writes the JSON file and opens the 3D preview.

To generate the file without opening the preview:

```bash
./nos create --out assets/world.json --preview=false
```

#### `create` options

| Option | Default | Description |
|---|---:|---|
| `--out`, `-o` | `assets/world.json` | Output path for the world JSON file. |
| `--name` | `Neon District Blockout` | Display name stored in the world. |
| `--rows` | `6` | Number of building rows; accepted range is 1–30. |
| `--cols` | `6` | Number of building columns; accepted range is 1–30. |
| `--spacing` | `30` | Distance between building centres; must be greater than zero. |
| `--road-width` | `9` | Road width; must be greater than zero and less than half the spacing. |
| `--seed` | `42` | Random seed used for repeatable placeholder dimensions and colors. |
| `--preview` | `true` | Open the 3D preview after generating the world. |

### Command 2: Replace a placeholder with a 3D model

Place your model file inside the project—for example, `assets/buildings/apartment.glb`—then run:

```bash
./nos replace \
  --world assets/world.json \
  --id BLD-001 \
  --model assets/buildings/apartment.glb
```

N2o finds `BLD-001`, stores the model path in the world JSON, and opens the preview by default. The model is uniformly scaled to fit within the placeholder's width, height, and depth without stretching its proportions.

To update the JSON without opening the preview:

```bash
./nos replace \
  --world assets/world.json \
  --id BLD-001 \
  --model assets/buildings/apartment.glb \
  --preview=false
```

#### `replace` options

| Option | Default | Description |
|---|---|---|
| `--world`, `-w` | `assets/world.json` | World JSON file to update. |
| `--id` | required | ID of the building placeholder, such as `BLD-001`. |
| `--model` | required | Path to the 3D model file. |
| `--preview` | `true` | Open the 3D preview after replacement. |

### Supported model formats

The current model-extension allowlist is:

- `.glb`
- `.gltf`
- `.obj`
- `.iqm`
- `.vox`
- `.m3d`

For building assets, **GLB** is a convenient choice because geometry and textures can be packaged together. FBX is not in the current allowlist; export from Blender to a supported format such as GLB instead.

### Edit a placeholder manually

World data is stored in `assets/world.json`. A building entry looks like this:

```json
{
  "id": "BLD-001",
  "name": "Building 001",
  "position": { "x": -75, "y": 0, "z": -75 },
  "size": { "x": 15, "y": 32, "z": 16 },
  "placeholder_color": "#66758A"
}
```

- `position` is the centre of the building's base. `y: 0` places the base on ground level.
- `size.x` is width, `size.y` is height, and `size.z` is depth.
- `placeholder_color` is a six-digit hexadecimal color.
- `model` is added when a real model is assigned. If there is no usable model, the renderer displays the placeholder box.

Keep the world JSON and the model files together when moving or sharing a project. Model paths are stored relative to the world JSON file.

## Typical workflow

1. Generate a blockout with `nos create`.
2. Open `assets/world.json` and adjust building positions and dimensions.
3. Create or prepare building assets in Blender.
4. Export assets to a supported format, preferably GLB.
5. Assign each asset to a building ID with `nos replace`.
6. Reopen the preview and iterate on the layout and assets.

## Development

Format Go source files:

```bash
gofmt -w $(find . -name '*.go' -not -path './vendor/*')
```

Run tests:

```bash
go test ./...
```

Run static checks:

```bash
go vet ./...
```

Build:

```bash
go build -o nos .
```

See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Project principles

- **Clarity:** world data should be understandable and editable.
- **Stable identity:** building IDs should remain stable when a layout is edited.
- **Replaceability:** temporary geometry should be easy to replace with production assets.
- **Automation:** common world-authoring tasks should be scriptable through `nos`.
- **Honest scope:** distinguish working features from planned engine capabilities.

## Community, support, and security

- Questions and ideas: see [COMMUNITY.md](COMMUNITY.md) and [SUPPORT.md](SUPPORT.md).
- Bugs and feature requests: use the GitHub issue templates in `.github/ISSUE_TEMPLATE/`.
- Contributions: read [CONTRIBUTING.md](CONTRIBUTING.md).
- Vulnerability reports: follow [SECURITY.md](SECURITY.md). Please do not publish security-sensitive details in a public issue.
- Sponsorship: see [SPONSORS.md](SPONSORS.md).

## License

**A license has not yet been selected for this repository.** Until a license is added by the project owner, do not assume that the source code may be copied, modified, redistributed, or used commercially. See [LICENSE-REQUIRED.md](LICENSE-REQUIRED.md). A license should be chosen before inviting broad external reuse or publishing a stable release.

---

**N2o — Block out fast. Iterate freely. Bring your world to life.**
