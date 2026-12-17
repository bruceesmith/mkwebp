# mkwebp

A lightweight, zero-CGo Go CLI tool for converting master photos and panoramas into responsive WebP derivative sets (`thumb`, `medium`, and `large`). Built to generate consistent, web-ready image assets for multi-platform apps without external `libwebp` system dependencies.

## Features

- **Pure Go / Zero CGo:** Uses `kolesa-team/go-webp/v2` for fast lossy WebP encoding (`PresetPhoto`, quality `75`) without requiring `gcc` or OS-level `libwebp` packages.
- **EXIF Orientation Correction:** Automatically reads EXIF orientation tags (`1`–`8`) and rotates/flips images upright before cropping or resizing.
- **High-Quality Downscaling:** Uses Catmull-Rom resampling (`golang.org/x/image/draw`) and automatically prevents upscaling if the source image is narrower than a target tier.
- **Aspect-Ratio & Focal-Point Cropping:** Supports custom aspect-ratio cropping (`-crop W:H`) anchored around a normalized focal point (`-focal X,Y`).
- **Hero Carousel Mode (`-hero`):** Decodes the master image once and outputs both desktop (`21:9`) and mobile (`4:5`) WebP sets in a single pass.

## Prerequisites

- **Go 1.27+**

## Installation & Build

```bash
go mod tidy
go build -o mkwebp .
```

## Development Tasks

This project uses [Task](https://taskfile.dev) (`Taskfile.yml`) for common build, quality, and maintenance workflows. Run `task --list` to view all available targets:

| Task            | Description                                                |
| :-------------- | :--------------------------------------------------------- |
| `task audit`    | Run quality control checks                                 |
| `task build`    | Build the application                                      |
| `task deps`     | Update dependencies                                        |
| `task generate` | Run code generation                                        |
| `task gosec`    | Run security static analysis on the module using `go tool` |
| `task test`     | Run the test suite                                         |

## Usage

```bash
./mkwebp [-out dir] [-slug name] [-hero] [-crop W:H] [-focal X,Y] <input-image>
```

### Flags

| Flag     | Default          | Description                                                                                                            |
| :------- | :--------------- | :--------------------------------------------------------------------------------------------------------------------- |
| `-out`   | `./media/webp`   | Base output directory where `thumb/`, `medium/`, and `large/` subdirectories are created.                              |
| `-slug`  | _input filename_ | Base filename for generated `.webp` files (defaults to the input filename without its extension).                      |
| `-hero`  | `false`          | Generates both `-desktop` (`21:9`) and `-mobile` (`4:5`) hero variants in a single run. Overrides `-crop`.             |
| `-crop`  | `""`             | Optional target aspect ratio in `W:H` format (e.g., `21:9`, `16:9`, `4:5`). Ignored when `-hero` is enabled.           |
| `-focal` | `0.5,0.5`        | Normalized focal point (`X,Y` between `0.0` and `1.0`) used to anchor crops. `0,0` is top-left; `1,1` is bottom-right. |

## Output Structure

### Standard Mode (Default or `-crop`)

Generates three responsive widths preserving aspect ratio:

```text
<out>/
├── thumb/<slug>.webp    # 400px wide
├── medium/<slug>.webp   # 800px wide
└── large/<slug>.webp    # 1600px wide
```

### Hero Carousel Mode (`-hero`)

Generates five files optimized for responsive `<picture>` art direction (`21:9` desktop, `4:5` mobile, skipping `large` for mobile):

```text
<out>/
├── thumb/<slug>-desktop.webp    # 400x171
├── medium/<slug>-desktop.webp   # 800x343
├── large/<slug>-desktop.webp    # 1600x686
├── thumb/<slug>-mobile.webp     # 400x500
└── medium/<slug>-mobile.webp    # 800x1000
```

## Examples

**1. Generate standard responsive tiers (preserving original panorama aspect ratio):**

```bash
./mkwebp ~/photos/tarana-nsw.jpg
```

**2. Generate desktop and mobile hero carousel variants with a custom focal point:**

```bash
./mkwebp -hero -focal 0.5,0.4 -out /var/app/media/webp ~/photos/tarana-nsw.jpg
```

**3. Crop to a custom aspect ratio using a database ID as the output slug:**

```bash
./mkwebp -crop 16:9 -focal 0.35,0.5 -slug 0195a3b2-tarana ~/photos/DSC_0421.JPG
```

## Acknowledgments

Developed with assistance from [Google Gemini 4 in a web browser](https://gemini.google.com) - Gemini set to Auto mode.
