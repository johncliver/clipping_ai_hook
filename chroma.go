package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"clipping_ia_hook/internal/ui"
)

// ══════════════════════════════════════════════════════════════
// Marca de agua con pantalla verde (Vavada): quita el verde con
// chromakey, limpia el reflejo verde (despill) y la pone encima
// del video durante TODA su duración (la marca se repite en bucle).
// ══════════════════════════════════════════════════════════════

var (
	// Ruta del video de marca de agua (fondo verde). Se guarda en procesados/.
	ChromaVideoPath string

	// Ancho del LOGO como % del ancho del video final (la campaña pide ~1/3).
	ChromaAnchoLogoPct = 33.0

	// El logo ocupa ~70% del ancho del video verde (en tu imagen: 283 de 404 px).
	// Se usa para calcular cuánto escalar el video verde completo.
	ChromaLogoFrac = 0.70

	// Posición del CENTRO del logo (0..1). 0.5/0.5 = centro de la pantalla.
	// Evita esquinas, borde superior, zona de caption (abajo) y botones (derecha).
	ChromaPosX = 0.50
	ChromaPosY = 0.50

	// Ajustes del chromakey. Sube similitud si queda verde; bájala si se come el logo.
	ChromaSimilitud = 0.20
	ChromaMezcla    = 0.08
)

// chromaDetectarVerde lee el píxel (2,2) del primer frame del video de marca
// de agua y devuelve el color como 0xRRGGBB. Si falla, usa un verde típico.
func chromaDetectarVerde(wmPath string) string {
	const fallback = "0x00D600"
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", wmPath,
		"-frames:v", "1", "-vf", "format=rgb24,crop=1:1:2:2",
		"-f", "rawvideo", "-")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil || out.Len() < 3 {
		return fallback
	}
	b := out.Bytes()
	return fmt.Sprintf("0x%02X%02X%02X", b[0], b[1], b[2])
}

// chromaDimensiones devuelve ancho y alto del primer stream de video.
func chromaDimensiones(path string) (int, int, error) {
	out, err := exec.Command("ffprobe", "-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height",
		"-of", "csv=s=x:p=0", path).Output()
	if err != nil {
		return 0, 0, fmt.Errorf("ffprobe: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("salida inesperada de ffprobe: %q", string(out))
	}
	w, e1 := strconv.Atoi(parts[0])
	h, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil {
		return 0, 0, fmt.Errorf("dimensiones inválidas: %q", string(out))
	}
	return w, h, nil
}

// ConstruirComandoChroma arma el comando ffmpeg:
//   - escala el video verde para que el logo mida ChromaAnchoLogoPct del ancho
//   - chromakey (quita el verde) + despill (quita el reflejo verde en los bordes)
//   - lo repite en bucle y lo superpone en toda la duración del video base
func ConstruirComandoChroma(base, wm, output, colorVerde string, baseW int) []string {
	wmW := int(float64(baseW) * ChromaAnchoLogoPct / 100.0 / ChromaLogoFrac)
	if wmW%2 != 0 {
		wmW++
	}

	fc := fmt.Sprintf(
		"[1:v]scale=%d:-2,"+
			"chromakey=color=%s:similarity=%.3f:blend=%.3f,"+
			"format=gbrap,despill=type=green,format=yuva420p[wm];"+
			"[0:v][wm]overlay=x=W*%.3f-w/2:y=H*%.3f-h/2:shortest=1:format=auto[vout]",
		wmW, colorVerde, ChromaSimilitud, ChromaMezcla, ChromaPosX, ChromaPosY)

	return []string{
		"-y",
		"-i", base,
		"-stream_loop", "-1", "-i", wm, // el bucle va ANTES del -i que repite
		"-filter_complex", fc,
		"-map", "[vout]",
		"-map", "0:a?",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "20",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		output,
	}
}

// doChromaWatermark: opción del menú. Pide el video verde, elige los videos
// destino y genera las versiones con marca en procesados/vavada/.
func doChromaWatermark(outDir string) bool {
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "🟩 Marca de agua con pantalla verde (chromakey)"))

	// 1) Video de marca de agua
	pathFile := filepath.Join(outDir, "watermark_path.txt")
	if ChromaVideoPath == "" {
		if data, err := os.ReadFile(pathFile); err == nil {
			ChromaVideoPath = strings.TrimSpace(string(data))
		}
	}
	prompt := "Ruta del video de marca de agua (verde)"
	if ChromaVideoPath != "" {
		prompt += " [Enter = " + filepath.Base(ChromaVideoPath) + "]"
	}
	if in := limpiarRuta(ui.Ask(prompt)); in != "" {
		ChromaVideoPath = in
	}
	if ChromaVideoPath == "" || !ui.Exists(ChromaVideoPath) {
		ui.ErrLn("No encuentro el video de marca de agua: " + ChromaVideoPath)
		return false
	}
	_ = os.WriteFile(pathFile, []byte(ChromaVideoPath), 0644)

	// 2) Videos destino
	var targets []string
	in := limpiarRuta(ui.Ask("Video destino (Enter = todos los clip_*.mp4 de " + outDir + "/)"))
	if in == "" {
		targets, _ = filepath.Glob(filepath.Join(outDir, "clip_*.mp4"))
		if len(targets) == 0 {
			ui.ErrLn("No hay clip_*.mp4 en " + outDir + "/")
			return false
		}
	} else {
		if !ui.Exists(in) {
			ui.ErrLn("No existe: " + in)
			return false
		}
		targets = []string{in}
	}

	// 3) Ajustes opcionales
	fmt.Printf("  %s tamaño logo %.0f%% · posición X %.2f Y %.2f · similitud %.2f\n",
		ui.Col(ui.Gray, "Ajustes:"), ChromaAnchoLogoPct, ChromaPosX, ChromaPosY, ChromaSimilitud)
	if strings.EqualFold(ui.Ask("¿Cambiar ajustes? (s/N)"), "s") {
		if v, err := strconv.ParseFloat(ui.Ask("Ancho del logo en % del video [33]"), 64); err == nil && v > 5 && v < 100 {
			ChromaAnchoLogoPct = v
		}
		if v, err := strconv.ParseFloat(ui.Ask("Posición vertical 0.1-0.9 (0.5 = centro) [0.5]"), 64); err == nil && v > 0 && v < 1 {
			ChromaPosY = v
		}
		if v, err := strconv.ParseFloat(ui.Ask("Posición horizontal 0.1-0.9 [0.5]"), 64); err == nil && v > 0 && v < 1 {
			ChromaPosX = v
		}
		if v, err := strconv.ParseFloat(ui.Ask("Similitud chromakey 0.05-0.5 [0.20]"), 64); err == nil && v > 0 && v < 1 {
			ChromaSimilitud = v
		}
	}

	verde := chromaDetectarVerde(ChromaVideoPath)
	ui.OKLn("Color de fondo detectado: " + verde)

	dest := filepath.Join(outDir, "chroma")
	if err := os.MkdirAll(dest, 0755); err != nil {
		ui.ErrLn("creando " + dest + ": " + err.Error())
		return false
	}

	// 4) Procesar
	ok := 0
	for i, t := range targets {
		w, _, err := chromaDimensiones(t)
		if err != nil {
			ui.WarnLn(filepath.Base(t) + ": " + err.Error())
			continue
		}
		out := filepath.Join(dest, filepath.Base(t))
		fmt.Println(ui.Col(ui.White, fmt.Sprintf("  → [%d/%d] %s", i+1, len(targets), filepath.Base(t))))
		if err := EjecutarFFmpeg(ConstruirComandoChroma(t, ChromaVideoPath, out, verde, w)); err != nil {
			ui.WarnLn("ffmpeg falló en " + filepath.Base(t) + ": " + err.Error())
			continue
		}
		ok++
	}

	ui.OKLn(fmt.Sprintf("%d/%d videos con marca de agua → %s/", ok, len(targets), dest))
	ui.WarnLn("Revisa que no quede verde alrededor del logo; si queda, sube la similitud (opción de ajustes)")
	return ok > 0
}
