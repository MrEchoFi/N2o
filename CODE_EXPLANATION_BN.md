# N2o — সহজ বাংলায় কোড ব্যাখ্যা

> এই ডকুমেন্টে `replace.go`, `render.go` এবং `world.go` — এই তিনটি ফাইল কীভাবে কাজ করে, সেটা একদম সহজ ভাষায় লেখা হয়েছে। ব্যাখ্যাটা শুধু কোড দেখে নয়, প্রজেক্টটা চালিয়ে যে **আসল আউটপুট** পাওয়া যায় (JSON ফাইল, টার্মিনাল মেসেজ, প্রিভিউ উইন্ডো) সেটার উপরও ভিত্তি করে লেখা।

---

## ১. এক নজরে প্রজেক্টটা কী করে

এই প্রজেক্টের নাম **n2o**, আর কমান্ডের নাম **`nos`**। এটা একটা ছোট CLI টুল, যেটা দিয়ে:

1. **একটা 3D শহর "ব্লকআউট" বানানো যায়** — শুধু বিল্ডিংয়ের বদলে সাদাসিধা বাক্স (placeholder box), রাস্তা আর মাঠ।
2. শহরটা `world.json` নামের একটা ফাইলে সেভ হয় — অর্থাৎ পুরো শহরটা আসলে **প্লেইন টেক্সট JSON**।
3. পরে যেকোনো **একটা বাক্সকে আসল 3D মডেল** (`.glb`, `.gltf` ইত্যাদি) দিয়ে বদলে দেওয়া যায়।
4. আর সবশেষে **Raylib** দিয়ে শহরটা 3D-তে খুলে ঘুরে দেখার (preview) ব্যবস্থা আছে।

তিনটা ফাইলের কাজ এক লাইনে:

| ফাইল | কাজ | সহজ উপমা |
|---|---|---|
| `internal/world/world.go` | শহরের ডেটা বানানো, সেভ, লোড, চেক করা | শহরের **নকশা + রেকর্ড খাতা** |
| `cmd/replace.go` | কমান্ড লাইন থেকে একটা বিল্ডিংয়ে মডেল বসানো | **নির্দেশনা দেওয়ার কেরানি** |
| `internal/render/render.go` | Raylib দিয়ে শহরটা স্ক্রিনে দেখানো | শহরের **মঞ্চ / ক্যামেরা** |

### ফাইলগুলোর সম্পর্ক (ডেটা কীভাবে ঘোরে)

```
ব্যবহারকারী
   │  nos create ...        nos replace ...
   ▼                            ▼
cmd/create.go               cmd/replace.go
   │                            │
   │  world.Generate()          │  world.Load()
   └──────────┬─────────────────┘
              ▼
      internal/world/world.go
      (Generate / Save / Load / Validate)
              │
              │  world.json  ←→  Go struct
              ▼
      internal/render/render.go
      (Raylib window: মাটি, রাস্তা, বিল্ডিং, মডেল)
```

মজার ব্যাপার হলো, `world.go` জানে না স্ক্রিনে কী দেখায়, আর `render.go` জানে না JSON ফাইলে কীভাবে লেখা হয়। মাঝখানে `World` নামের একটা সাধারণ Go struct আছে — সেই struct-ই তিনজনের সাধারণ ভাষা।

---

## ২. `world.go` — শহরের ডেটা ও ফাইল

ফাইল: `internal/world/world.go`

### ২.১ ডেটা স্ট্রাকচার = JSON-এর ছবি

Go-এর struct আর JSON-এর key প্রায় একই জিনিস। যেমন `Building`:

```go
type Building struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Position         Vec3   `json:"position"`
	Size             Vec3   `json:"size"`
	PlaceholderColor string `json:"placeholder_color"`
	Model            string `json:"model,omitempty"`
}
```

`json:"id"` মানে — Go-তে फील्डের নাম `ID`, কিন্তু ফাইলে লেখা হবে `"id"`।

আসল `assets/world.json`-এ এই struct-টা এরকম দেখায়:

```json
{
  "id": "BLD-015",
  "name": "Building 015",
  "position": { "x": -15, "y": 0, "z": -15 },
  "size": { "x": 15.039421, "y": 13.329609, "z": 14.282547 },
  "placeholder_color": "#6A6880",
  "model": "buildings/castle.glb"
}
```

এখানে মনে রাখার মতো তিনটা কথা:

- **`Position` হলো বিল্ডিংয়ের তলার (base) কেন্দ্র** — পুরো বাক্সের মাঝখান নয়। তাই সব বিল্ডিংয়ের `y` সাধারণত `0`।
- **`Size`** বলছে বাক্সটা কত চওড়া (x), কত উঁচু (y), কত গভীর (z)।
- **`model,omitempty`** — মডেল না থাকলে JSON-এ `model` লাইনটাই আসবে না। এটাই "placeholder" অবস্থা।

`Vec3`/`Vec2` শুধু x,y,z বা x,y ধরে রাখার ছোট বাক্স। `World` হলো সবচেয়ে বড় struct — শহরের নাম, মাটি, রাস্তা, বিল্ডিং সব একসাথে।

### ২.২ `Generate()` — শহর বানানোর কারখানা

এই ফাংশন একটা **গ্রিড (rows × cols)** ধরে শহর বানায়।

```go
mapWidth := float32(opts.Cols)*opts.Spacing + opts.Spacing
mapDepth := float32(opts.Rows)*opts.Spacing + opts.Spacing
```

অর্থাৎ, ৪টা কলাম আর ৩০ স্পেসিং হলে শহরের প্রস্থ = `4*30 + 30 = 150`। মাঠ (`GroundSize`) তার চেয়ে ৩০ ইউনিট বড় — চারপাশে একটু ফাঁকা জায়গা থাকে।

শুরুর বিন্দু ঠিক হয় এভাবে:

```go
startX := -float32(opts.Cols-1) * opts.Spacing / 2
startZ := -float32(opts.Rows-1) * opts.Spacing / 2
```

এতে শহরের **মাঝখানটা (0,0)** হয়। অর্থাৎ ক্যামেরা/map-এর কেন্দ্র থেকে শহর সমানভাবে দুই দিকে ছড়ায়।

**রাস্তা:** দুটি লুপ —

- `Rows-1` টা আড়াআড়ি রাস্তা (X অক্ষ বরাবর) — দুই সারির বিল্ডিংয়ের মাঝে।
- `Cols-1` টা লম্বালম্বি রাস্তা (Z অক্ষ বরাবর) — দুই কলামের মাঝে।

তাই মোট রাস্তা = `(Rows-1) + (Cols-1)`। যেমন ৬×৬ শহরে ৫+৫ = ১০টা রাস্তা — `assets/world.json`-এ ঠিক তাই আছে।

**বিল্ডিং:** গ্রিডের প্রতিটা ঘরে একেকটা বাক্স, র্যান্ডম মাপে:

```go
width := 13 + rng.Float32()*4.5   // 13 থেকে 17.5
depth := 13 + rng.Float32()*4.5
height := 12 + rng.Float32()*34   // 12 থেকে 46
```

তারপর ID হয় `BLD-001`, `BLD-002` ... (`fmt.Sprintf("BLD-%03d", index)`)।

> **`Seed` কেন?** `rand.NewSource(opts.Seed)` ব্যবহার করায় একই seed দিলে **প্রতিবার একই শহর** তৈরি হয়। এতে টেস্ট করা আর ছবি মেলানো সহজ হয়। `--seed 42` ডিফল্ট।

### ২.৩ `Save()` — নিরাপদে ফাইলে লেখা

`Save` তিনটা কাজ করে:

1. **আগে `Validate`** — খারাপ ডেটা ফাইলে লিখবে না।
2. **ফোল্ডার বানায়** — `os.MkdirAll(filepath.Dir(path), 0o755)`, যাতে `assets/` না থাকলেও তৈরি হয়ে যায়।
3. **সুন্দর JSON লেখে** — `json.MarshalIndent(w, "", "  ")` মানে দুই স্পেস ইন্ডেন্ট, মানুষ পড়তে পারবে।

তারপর একটা চতুর কৌশল:

```go
tmp := path + ".tmp"
os.WriteFile(tmp, data, 0o644)   // আগে tmp ফাইলে লেখে
os.Rename(tmp, path)             // তারপর আসল নামে বদলায়
```

কেন? যদি লেখার মাঝপথে কম্পিউটার বন্ধ হয়ে যায়, তাহলে আসল `world.json` **অর্ধেক লেখা** অবস্থায় নষ্ট হবে না — আগের ফাইলটাই ঠিক থাকে। এটাকে বলে **atomic write**।

### ২.৪ `Load()` — ফাইল পড়া

সোজা তিন ধাপ: `os.ReadFile` → `json.Unmarshal` → `Validate`। কোনো ধাপে সমস্যা হলে পরিষ্কার error ফেরত দেয়, যেমন:

```text
read world file: ...
parse world JSON: ...
unsupported world version 2 (expected 1)
```

### ২.৫ `Validate()` — ফাইলটা বিশ্বাস করার আগে পরীক্ষা

চারটা জিনিস দেখে:

| চেক | কেন দরকার |
|---|---|
| `Version == 1` | ভবিষ্যতে ফরম্যাট বদলালে পুরনো ফাইল ভুলভাবে পড়া আটকাতে |
| বিল্ডিং সংখ্যা > 0 | খালি শহর দেখানোর মানে নেই |
| ID খালি নয় | `replace --id` দিয়ে খুঁজে পাওয়া যাবে |
| ID ডুপ্লিকেট নয় | একই ID দুইটা বিল্ডিংয়ে থাকলে `replace` কোনটা বদলাবে, বোঝা যাবে না |
| `Size` ধনাত্মক | শূন্য বা ঋণাত্মক মাপের বাক্স আঁকা যায় না |

### ২.৬ `SupportedModelExtension()` — কোন ফাইল চলবে

```go
case ".glb", ".gltf", ".obj", ".iqm", ".vox", ".m3d":
	return true
```

Raylib এই ছয়টা ফরম্যাট লোড করতে পারে। `.fbx`-এর মতো ফরম্যাট দিলে আগেই আটকে দেওয়া হয় — পরে প্রিভিউতে গিয়ে গোলমাল না হয়। `world_test.go`-তে এটার টেস্টও আছে।

### ২.৭ আসল আউটপুট

আমি ৩ সারি × ৪ কলামে একটা টেস্ট শহর বানিয়ে দেখেছি:

```console
$ ./nos create --out /tmp/opencode/demo-world.json \
    --name "Demo District" --rows 3 --cols 4 \
    --spacing 30 --road-width 9 --seed 42 --preview=false

World created: /tmp/opencode/demo-world.json
Building placeholders: 12
```

`3 × 4 = 12` — কোডের `Rows * Cols` হিসাব আর আউটপুট মিলে গেছে। টেস্টও পাস করে:

```console
$ go test ./...
ok  	github.com/MrEchoFi/n2o/internal/world	0.003s
```

---

## ৩. `replace.go` — এক বাক্সকে আসল মডেল বানানো

ফাইল: `cmd/replace.go`

এটা **Cobra** লাইব্রেরির একটা কমান্ড। ব্যবহার:

```console
nos replace --world assets/world.json --id BLD-001 --model assets/buildings/castle.glb
```

### ৩.১ ফ্ল্যাগগুলো

| ফ্ল্যাগ | ডিফল্ট | মানে |
|---|---|---|
| `-w`, `--world` | `assets/world.json` | কোন শহরের ফাইল |
| `--id` | (আবশ্যক) | কোন বিল্ডিং, যেমন `BLD-001` |
| `--model` | (আবশ্যক) | মডেল ফাইলের পাথ |
| `--preview` | `true` | বদলানোর পরে 3D প্রিভিউ খুলবে কি না |

### ৩.২ কোডটা ধাপে ধাপে

**ধাপ ১ — ফাঁকা ইনপুট আটকানো**

```go
if strings.TrimSpace(replaceID) == "" {
	return fmt.Errorf("--id is required!!")
}
```

`TrimSpace` দিয়ে শুধু স্পেস দিলেও ধরা পড়ে। এছাড়া `MarkFlagRequired("id")` আর `MarkFlagRequired("model")` Cobra-কেও বলে দেয় এগুলো ছাড়া কমান্ড চলবে না।

**ধাপ ২ — পাথ ঠিক করা ও মডেল ফাইল আছে কি না দেখা**

```go
absWorld, _ := filepath.Abs(replaceWorld)
absModel, _ := filepath.Abs(replaceModel)
os.Stat(absModel)   // ফাইলটা সত্যিই আছে?
```

`filepath.Abs` মানে বর্তমান ফোল্ডারের সাপেক্ষে পাথটাকে **পূর্ণ পাথ** বানানো। তারপর `os.Stat` দিয়ে দেখা হয় ফাইলটা সত্যিই ডিস্কে আছে কি না।

**ধাপ ৩ — এক্সটেনশন চেক**

```go
ext := strings.ToLower(filepath.Ext(absModel))
if !world.SupportedModelExtension(ext) {
	return fmt.Errorf("unsupported model extension %q; ...", ext)
}
```

`world` প্যাকেজের সেই একই ফাংশন। তাই `replace` আর `render` — দুজনেই **একই নিয়ম** মানে।

**ধাপ ৪ — শহর লোড**

```go
w, err := world.Load(absWorld)
```

লোড হওয়ার সাথে সাথে `Validate`-ও চলে যায়। ভুল ফাইল হলে এখানেই থেমে যাবে।

**ধাপ ৫ — পাথকে "আপেক্ষিক" বানানো (এটা খুব গুরুত্বপূর্ণ)**

```go
relModel, _ := filepath.Rel(filepath.Dir(absWorld), absModel)
relModel = filepath.ToSlash(relModel)
```

`world.json` যে ফোল্ডারে আছে, তার **সাপেক্ষে** মডেলের পাথ বের করা হয়। যেমন `assets/world.json` আর `assets/buildings/castle.glb` হলে ফল হয়:

```json
"model": "buildings/castle.glb"
```

**কেন?** পুরো প্রজেক্ট ফোল্ডারটা যদি অন্য জায়গায় কপি করা হয় (বা Git-এ শেয়ার করা হয়), তাহলে `/home/mrechofi/...` এর মতো পূর্ণ পাথ আর কাজ করবে না। আপেক্ষিক পাথ হলে প্রজেক্টটা **যেকোনো জায়গায় সরানো যায়**।

`filepath.ToSlash` কেন? Windows-এ পাথ হয় `buildings\castle.glb`; সেটাকে `buildings/castle.glb` বানানো হয়, যাতে JSON সব OS-এ একই রকম থাকে।

> **সতর্কতা:** মডেল যদি `world.json`-এর ফোল্ডারের বাইরে থাকে, তাহলে `../../home/...` ধরনের অদ্ভুত পাথ লেখা হবে। আমি `/tmp`-এ বানানো শহরে প্রজেক্টের মডেল দিয়ে চালিয়ে ঠিক এটাই দেখেছি:
>
> ```text
> Replaced placeholder BLD-005 with model ../../home/mrechofi/Projects/n2o/assets/buildings/castle.glb
> ```
>
> তাই মডেল ফাইল `assets/buildings/`-এর ভেতরে রাখাই ভালো।

**ধাপ ৬ — সঠিক বিল্ডিং খোঁজা**

```go
for i := range w.Buildings {
	if w.Buildings[i].ID == replaceID {
		w.Buildings[i].Model = relModel
		found = true
		break
	}
}
if !found {
	return fmt.Errorf("building ID %q was not found in %s", replaceID, absWorld)
}
```

লক্ষ্য করার বিষয়: `for i := range ...` দিয়ে **ইনডেক্স** ধরে বদলানো হচ্ছে, `for _, b := range ...` দিয়ে নয়। কারণ `b` হলো কপি; কপি বদলালে আসল list বদলায় না। এটা Go-তে খুব সাধারণ ভুল।

**ধাপ ৭ — সেভ ও মেসেজ**

```go
world.Save(absWorld, w)
fmt.Printf("Replaced placeholder %s with model %s\n", replaceID, relModel)
```

**ধাপ ৮ — চাইলে প্রিভিউ**

```go
if replacePreview {
	return render.Open(absWorld, w)
}
```

খেয়াল করুন — `replace.go` নিজে কিছু আঁকে না। শুধু `render` প্যাকেজকে ডাকে।

### ৩.৩ আসল আউটপুট ও এরর

সফল হলে (প্রজেক্টের নিজের `assets/world.json`, `BLD-001`-এ castle বসিয়ে):

```console
$ ./nos replace --id BLD-001 --model assets/buildings/castle.glb --preview=false
Replaced placeholder BLD-001 with model buildings/castle.glb
```

JSON-এ তখন সেই বিল্ডিংয়ে যোগ হয়:

```json
"model": "buildings/castle.glb"
```

ভুল ID দিলে:

```console
$ ./nos replace --id BLD-999 --model assets/buildings/castle.glb --preview=false
Error: building ID "BLD-999" was not found in /tmp/opencode/demo-world.json
```

ফ্ল্যাগ না দিলে (Cobra নিজেই ধরে):

```text
required flag(s) "id", "model" not set
```

অর্থাৎ, ইনপুট ভুল হলে **কোনো ফাইল বদলায় না** — এটা ভালো ডিজাইন।

---

## ৪. `render.go` — শহরটা স্ক্রিনে দেখা

ফাইল: `internal/render/render.go`

এখানে **Raylib-Go** ব্যবহার করা হয়েছে। রেন্ডারিং মানে প্রতিবার স্ক্রিনে ছবি এঁকে দেখানো — অনেকটা ফ্লিপবুকের মতো, এক সেকেন্ডে ৬০টা পাতা।

### ৪.১ `Open()` — মূল প্রবেশদ্বার

```go
rl.InitWindow(1440, 900, "N2o | Raylib-Go 3D City Blockout")
defer rl.CloseWindow()
rl.SetTargetFPS(60)
```

- উইন্ডো **1440×900**, সেকেন্ডে **৬০ ফ্রেম**।
- `defer` মানে ফাংশন শেষ হওয়ার সময় উইন্ডো বন্ধ হবে — ভুল করেও খোলা থাকবে না।

তারপর মডেল লোড করে, ক্যামেরা বানায়, আর **গেম লুপ** শুরু করে:

```go
for !rl.WindowShouldClose() {   // ESC বা উইন্ডোর X চাপলে বন্ধ
	// ১. ইনপুট পড়া
	// ২. ক্যামেরা সরানো
	// ৩. দৃশ্য আঁকা
}
```

`WindowShouldClose()` প্রতিটা ফ্রেমে জিজ্ঞেস করে — "ইউজার কি বন্ধ করতে চায়?" যতক্ষণ "না", ততক্ষণ লুপ চলবে।

### ৪.২ `loadWorldModels()` — JSON-এর মডেল পাথ থেকে আসল 3D মডেল

এটা `replace`-এর সাথে মিলিয়ে কাজ করে:

```go
worldDir, _ := filepath.Abs(filepath.Dir(worldPath))
modelPath := filepath.Join(worldDir, filepath.FromSlash(b.Model))
```

মানে — JSON-এ লেখা `buildings/castle.glb` কে `world.json`-এর ফোল্ডারের সাথে জুড়ে **পূর্ণ পাথ** বানানো হয়। এটাই ৩.২ ধাপ ৫-এর উল্টো কাজ।

তারপর একটা লম্বা "দয়া করে ভাঙবেন না" চেকলিস্ট:

```go
if b.Model == "" { continue }                       // মডেল নেই → বাক্স দেখাও
if !world.SupportedModelExtension(...) { continue } // ভুল ফরম্যাট → বাক্স দেখাও
if _, err := os.Stat(modelPath); err != nil { continue } // ফাইল নেই → বাক্স দেখাও
model := rl.LoadModel(modelPath)
if !rl.IsModelValid(model) { continue }             // লোড হয়নি → বাক্স দেখাও
```

কোনো কারণে মডেল লোড না হলে প্রোগ্রাম **ক্র্যাশ করে না** — টার্মিনালে ওয়ার্নিং দিয়ে সেই বিল্ডিংয়ের জায়গায় সাধারণ বাক্স দেখায়:

```text
WARNING: model for BLD-002 could not be found (...); showing its placeholder.
```

সফল হলে আসল লগ এমন:

```text
INFO: FILEIO: [/home/mrechofi/Projects/n2o/assets/buildings/castle.glb] File loaded successfully
INFO: MODEL: [...] Model basic data (glb) loaded successfully
INFO:     > Meshes count: 1
INFO:     > Materials count: 1 (+1 default)
WARNING: MODEL: [...] Indices data converted from u32 to u16, possible loss of data
```

শেষের ওয়ার্নিংটা Raylib-এর নিজের; মডেল বড় হলে সে ইনডেক্স ছোট ফরম্যাটে বদলায় — সেটা শুধু তথ্য, বাগ নয়।

লোড হওয়া মডেল `map[string]loadedModel`-এ রাখা হয়, **key হলো বিল্ডিংয়ের ID** (যেমন `BLD-015`)। তাই আঁকার সময় পরপর খোঁজা লাগে না, সোজা ID দিয়ে পাওয়া যায়। প্রতিটা মডেলের সাথে তার **bounding box**-ও রাখা হয় — মাপার জন্য।

### ৪.৩ `makeCamera()` — ক্যামেরা কোথায় বসবে

```go
maxExtent := max(w.GroundSize.X, w.GroundSize.Y)
maxHeight := সবচেয়ে উঁচু বিল্ডিংয়ের উচ্চতা
```

ক্যামেরা বসে শহরের এক কোণে, একটু উঁচুতে:

```go
position   = (maxExtent*0.10, maxHeight*0.85+22, maxExtent*0.78)
target     = (0, maxHeight*0.20, 0)   // শহরের মাঝখানে তাক করা
fieldOfView = 60
```

মানে — শহর বড় হলে ক্যামেরাও দূরে সরে যায়, লম্বা বিল্ডিং থাকলে আরও উঁচুতে ওঠে। তাই কখনোই শহরটা ক্যামেরার ভেতরে ঢুকে যায় না।

### ৪.৪ কন্ট্রোল — কী চাপলে কী হয়

`--preview=true` দিয়ে চালালে HUD-তে লেখা থাকে:

```text
WASD: move  |  Mouse: look  |  TAB: release/capture mouse  |  ESC: exit
```

কোডে এই ইনপুটগুলো এভাবে পড়া হয়:

```go
if rl.IsKeyDown(rl.KeyW) { forward += 1 }
if rl.IsKeyDown(rl.KeyS) { forward -= 1 }
if rl.IsKeyDown(rl.KeyD) { right += 1 }
if rl.IsKeyDown(rl.KeyA) { right -= 1 }
```

**ডায়াগোনাল ঠিক করা:** W+D একসাথে চাপলে গতি `(1,1)` হয়, যার দৈর্ঘ্য √2 ≈ 1.41। তখন ক্যামেরা সোজা W চাপার চেয়ে ৪১% দ্রুত চলে যায়। এটা ঠিক করতে normalization:

```go
length := sqrt(forward*forward + right*right)
if length > 1 { forward /= length; right /= length }
```

**স্প্রিন্ট:** Shift চেপে থাকলে গতি `5.4 × 2.0 = 10.8`।

**dt (delta time):** প্রতিটা মুভমেন্টে `dt = GetFrameTime()` গুণ করা হয়। এতে কম শক্তির কম্পিউটারে ফ্রেম কম পড়লেও গতি **একই থাকে** — নইলে ধীর মেশিনে ইউজার আস্তে হাঁটত।

**মাউস লুক ও জুম:**

```go
rotation = mouseDelta * 0.17      // মাউস সরালে তাকানোর দিক বদলায়
zoom     = -wheel * 4.0           // হুইল উপরে → সামনে এগোয়
rl.UpdateCameraPro(&camera, movement, rotation, zoom)
```

**TAB:** মাউস ধরা/ছাড়া টগল করে। মাউস ধরা অবস্থায় কার্সর লুকায়, তাই মাউস নড়ালেই ক্যামেরা ঘোরে। TAB চাপলে কার্সর ফিরে আসে — তখন মেনু/উইন্ডোতে কাজ করা যায়।

**ESC:** উইন্ডো বন্ধ (Raylib নিজেই সামলায়)।

### ৪.৫ আঁকার তিনটা স্তর

প্রতি ফ্রেমে এই ক্রমে আঁকা হয়:

```go
rl.BeginDrawing()
rl.ClearBackground(আকাশি নীল)   // (135, 184, 220)
rl.BeginMode3D(camera)

drawGround(w)      // মাটি + গ্রিড
drawRoads(w)       // রাস্তা
drawBuildings(w)   // বিল্ডিং (মডেল বা বাক্স)

rl.EndMode3D()
drawHUD(...)       // 2D লেখা
rl.EndDrawing()
```

**`drawGround`** — বড় একটা সমতল, একটু নিচে (`y = -0.04`)। সাথে ৮০ ভাগের হালকা গ্রিড, যাতে বোঝা যায় এটা এখনো ব্লকআউট। রাস্তা `y = 0.025/0.026`-এ বসানো, তাই মাটির সাথে **z-fighting** (দুই সমতল একই জায়গায় থেকে মিশে যাওয়া) হয় না, আবার বিল্ডিংয়ের তলার নিচেও থাকে না।

**`drawRoads`** — `world.Roads`-এর প্রতিটার জন্য একটা সমতল।

**`drawBuildings`** — এই অংশটাই `replace`-এর ফল দেখায়:

```go
if item, ok := models[b.ID]; ok && drawFittedModel(item, b) {
	drawBuildingBounds(b, সবুজ রঙ)
	continue
}
// মডেল না থাকলে / আঁকা না গেলে — সাধারণ বাক্স
```

অর্থাৎ, **মডেল থাকলে মডেল**, না থাকলে **ধূসর/রঙিন বাক্স + কালো তারের ফ্রেম**। মডেলের চারপাশে **হালকা সবুজ বাউন্ডিং বক্স** (`RGB 70,220,190`) আঁকা হয়, যাতে বোঝা যায় কোন বিল্ডিং স্লটটা মডেল দিয়ে ভরা হয়েছে।

### ৪.৬ `drawFittedModel()` — মডেলকে বাক্সের ভেতরে বসানোর অঙ্ক

এটাই `render.go`-এর সবচেয়ে চতুর অংশ। সমস্যা: castle.glb-এর নিজের মাপ হয়তো ৩০০ ইউনিট, আর বিল্ডিং স্লটের মাপ ১৫ ইউনিট। আবার কোনো মডেল হয়তো লম্বা, কোনোটা চওড়া।

সমাধান — **একটাই স্কেল, তিন অক্ষে**:

```go
scale := minFloat(
	b.Size.X / sizeX,   // মডেলের চওড়া
	b.Size.Y / sizeY,   // মডেলের উচ্চতা
	b.Size.Z / sizeZ,   // মডেলের গভীরতা
)
```

কেন `min`? ধরুন স্লট ১০×২০×১০, আর মডেল ৫×৫×৫। অনুপাত হয় ২, ৪, ২। সবচেয়ে ছোটটা (২) নিলে মডেল ১০×১০×১০ হবে — স্লটের ভেতরে **পুরোপুরি ঢুকে যাবে**, কিন্তু চ্যাপ্টা বা টানা হবে না। বড়টা নিলে মডেল স্লটের ছাদ ফুটো করে বেরিয়ে যেত।

তারপর **অবস্থান ঠিক করা**:

```go
position = (
	b.Position.X - (bounds.Min.X + bounds.Max.X) * 0.5 * scale, // আড়াআড়ি কেন্দ্রে
	b.Position.Y - bounds.Min.Y * scale,                        // পা মাটিতে
	b.Position.Z - (bounds.Min.Z + bounds.Max.Z) * 0.5 * scale, // গভীরতায় কেন্দ্রে
)
```

মডেলের নিজের "শূন্য বিন্দু" যেখানেই থাকুক, এতে তার **তলা-মাঝ** বিল্ডিংয়ের base-এর উপর ঠিক বসে। Y-অক্ষ উপরের দিকে, তাই `Min.Y` বিয়োগ করা হয় যাতে মডেলের পা `y=0`-এ থাকে — মাটির নিচে ডুবে না, ভেসেও না।

শেষে:

```go
rl.DrawModelEx(model, position, (0,1,0), 0, (scale, scale, scale), সাদা)
```

`(0,1,0)` মানে Y-অক্ষকে কেন্দ্র করে ঘোরানো, আর এখানে কোণ `0` — মডেল ঘোরানো হয় না।

যদি মডেলের কোনো মাপ শূন্যের কাছাকাছি হয় (ভাঙা মডেল), তাহলে ফাংশন `false` ফেরত দেয় — তখন বাক্স placeholder দেখানো হয়। আবার ক্র্যাশের হাত থেকে বাঁচানো।

### ৪.৭ HUD — স্ক্রিনে লেখা তথ্য

```go
rl.DrawRectangle(14, 14, 530, 94, গাঢ় নীল স্বচ্ছ)   // উপরে বাঁয়ে বাক্স
rl.DrawText("N2o  /  3D CITY BLOCKOUT", ...)
rl.DrawText(fmt.Sprintf("%s  |  %d building slots", w.Name, len(w.Buildings)), ...)
```

দ্বিতীয় বাক্সে কন্ট্রোলের নির্দেশনা, ডান দিকে সবুজ রঙে:

```text
MOUSE CAPTURED   (অথবা MOUSE FREE)
```

আর `rl.DrawFPS(...)` দিয়ে ডান দিকে FPS দেখায়।

`parseColor()` ছোট্ট সহায়ক: JSON-এর `"#66758A"` কে Raylib-এর রঙে বদলায়। ভুল ফরম্যাট হলে fallback রঙ (যেমন ধূসর/সবুজ) ব্যবহার করে — আবারও "ক্র্যাশ নয়" নীতি।

### ৪.৮ প্রিভিউ চালানোর আসল আউটপুট

```console
$ ./nos replace --id BLD-015 --model assets/buildings/castle.glb --preview=true
Replaced placeholder BLD-015 with model buildings/castle.glb
INFO: Initializing raylib 6.2
INFO: Platform backend: DESKTOP (LINUX)
INFO: DISPLAY: Device initialized successfully
INFO:     > Screen size:  1440 x 900
INFO:     > Render size:  1440 x 900
INFO: GL: Renderer: AMD Radeon 760M Graphics ...
INFO: FONT: Default font loaded successfully (224 glyphs)
INFO: FILEIO: [.../assets/buildings/castle.glb] File loaded successfully
INFO: MODEL: [...] Model basic data (glb) loaded successfully
```

উইন্ডোতে যা দেখা যায়:

- আকাশি নীল ব্যাকগ্রাউন্ড,
- গাঢ় সবুজ মাটি আর রাস্তা,
- গ্রিডের উপরে বিল্ডিং বাক্সগুলো,
- `BLD-015`-এ **castle.glb মডেল**, চারপাশে হালকা সবুজ বাউন্ডিং বক্স,
- উপরে বাঁয়ে শহরের নাম ও "building slots", নিচে কন্ট্রোলের লেখা, ডানে FPS।

`assets/world.json`-এ আগে থেকেই `BLD-015`-তে `buildings/castle.glb` আছে — তাই শুধু `--preview=true` দিয়ে ওপেন করলেও মডেলটা দেখা যায়।

---

## ৫. পুরো যাত্রা — একসাথে

```console
# ১) নতুন শহর বানাও (১২টা বিল্ডিং স্লট), প্রিভিউ ছাড়া
./nos create --out assets/world.json --name "My District" \
    --rows 3 --cols 4 --spacing 30 --road-width 9 --seed 42 --preview=false
# World created: assets/world.json
# Building placeholders: 12

# ২) এক বিল্ডিংয়ে মডেল বসাও, প্রিভিউ ছাড়া
./nos replace --world assets/world.json --id BLD-001 \
    --model assets/buildings/castle.glb --preview=false
# Replaced placeholder BLD-001 with model buildings/castle.glb

# ৩) এখন 3D-তে দেখো
./nos replace --world assets/world.json --id BLD-001 \
    --model assets/buildings/castle.glb --preview=true

# অথবা সরাসরি শুধু শহরটা দেখতে (আগে থেকে সেভ করা মডেলসহ):
./nos create --preview=true --out /tmp/look.json
```

ভেতরে ভেতরে ডেটার যাত্রা:

```
create flags
   → world.Generate(opts)        // শহরের struct
   → world.Save(path, w)         // Validate + JSON লেখা
   → render.Open(path, w)        // চাইলে উইন্ডো

replace flags
   → world.Load(path)             // JSON পড়া + Validate
   → b.Model = আপেক্ষিক পাথ
   → world.Save(path, w)          // ফাইলে ফিরে লেখা
   → render.Open(path, w)         // চাইলে উইন্ডো

render.Open
   → loadWorldModels             // প্রতিটা model পাথ → Raylib Model
   → গেম লুপ: ইনপুট → ক্যামেরা → আঁকা
```

---

## ৬. মনে রাখার মতো ছোট ছোট পয়েন্ট

1. **`world.go` হলো একমাত্র সত্যের উৎস (single source of truth)।** `replace` আর `render` — দুজনেই একই `Building`/`World` struct আর একই `SupportedModelExtension` ব্যবহার করে। নিয়ম এক জায়গায় বদলালে সব জায়গায় বদলে যায়।

2. **`Position` = বিল্ডিংয়ের তলার কেন্দ্র, মাঝখান নয়।** বাক্স আঁকার সময় কোড নিজেই `Position.Y + Size.Y/2` করে কেন্দ্র বের করে।

3. **মডেলের পাথ সবসময় `world.json`-এর সাপেক্ষে।** তাই প্রজেক্ট ফোল্ডার সরানো/git-এ শেয়ার করা নিরাপদ। তবে মডেল `assets/buildings/`-এ রাখাই ভালো, নইলে `../../...` পাথ তৈরি হয়।

4. **ভুল মডেল প্রোগ্রাম ভাঙে না।** আগে এক্সটেনশন/ফাইল/লোড — তিনবার চেক; ব্যর্থ হলে শুধু ওয়ার্নিং + placeholder বাক্স।

5. **`Save` atomic।** `.tmp` ফাইলে লিখে তারপর rename — হঠাৎ বিদ্যুৎ গেলেও পুরনো `world.json` নষ্ট হয় না।

6. **`--preview=false` দিয়ে UI ছাড়া চালানো যায়।** স্ক্রিপ্ট, CI বা SSH-তে এটাই দরকার — শুধু ফাইল তৈরি/বদল হবে।

7. **একই `--seed` = একই শহর।** র‍্যান্ডম দেখালেও আসলে পুনরাবৃত্তিযোগ্য।

8. **ক্যামেরার গতি frame rate-এর উপর নির্ভর করে না**, কারণ সব মুভমেন্টে `dt` গুণ করা হয়।

---

## ৭. কোন ফাইলে কী — এক নজরে সারণি

| ফাইল | প্রধান ফাংশন/টাইপ | কাজ |
|---|---|---|
| `internal/world/world.go` | `Vec2`, `Vec3`, `Road`, `Building`, `World` | ডেটার আকৃতি (JSON-এর সাথে মেলে) |
| | `Generate` | rows×cols গ্রিড, রাস্তা, র্যান্ডম বিল্ডিং, `BLD-001` ID |
| | `Save` | Validate → JSON (2-space indent) → tmp → rename |
| | `Load` | পড়া → parse → Validate |
| | `Validate` | version, বিল্ডিং আছে, ID ইউনিক, size > 0 |
| | `SupportedModelExtension` | `.glb .gltf .obj .iqm .vox .m3d` |
| `cmd/replace.go` | `replaceCmd` | `nos replace` কমান্ড |
| | ফ্ল্যাগ | `-w/--world`, `--id`, `--model`, `--preview` |
| | RunE | চেক → Abs path → Load → relative path → ID খোঁজা → Save → render |
| `internal/render/render.go` | `Open` | 1440×900 উইন্ডো, 60 FPS, গেম লুপ |
| | `loadWorldModels` | JSON পাথ → Raylib Model (নিরাপদ চেকসহ) |
| | `makeCamera` | শহরের মাপ অনুযায়ী ক্যামেরা |
| | `drawGround/drawRoads/drawBuildings` | 3D দৃশ্য |
| | `drawFittedModel` | uniform scale + base-এ বসানো |
| | `drawBuildingBounds` | সবুজ বাউন্ডিং বক্স |
| | `drawHUD`, `parseColor`, `minFloat` | স্ক্রিনের লেখা ও ছোট হেল্পার |

---

*এই ডকুমেন্টটা প্রজেক্টের কোড, `assets/world.json`, `go test ./...`-এর ফল, এবং `create`/`replace`/`--preview` চালিয়ে পাওয়া আসল টার্মিনাল আউটপুট দেখে লেখা।*
