package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"

	"clipping_ia_hook/internal/ui"
)

type tpFuente struct {
	Nombre  string
	Archivo string
}

type tpColor struct {
	Nombre string
	Hex    string // RRGGBB
}

var tpFuentes = []tpFuente{
	{"Arial Bold", "arialbd.ttf"},
	{"Impact", "impact.ttf"},
	{"Segoe UI Black", "seguibl.ttf"},
	{"Comic Sans Bold", "comicbd.ttf"},
	{"Verdana Bold", "verdanab.ttf"},
	{"Georgia Bold", "georgiab.ttf"},
	{"Times New Roman Bold", "timesbd.ttf"},
	{"Courier New Bold", "courbd.ttf"},
}

var tpColores = []tpColor{
	{"Blanco", "FFFFFF"},
	{"Amarillo", "FFD400"},
	{"Rojo", "FF2D2D"},
	{"Verde", "2DFF6E"},
	{"Cyan", "00E5FF"},
	{"Naranja", "FF8A00"},
	{"Rosa", "FF4FB8"},
	{"Negro", "000000"},
}

// Carpetas donde se buscan las fuentes del sistema.
var tpDirsFuentes = []string{
	`C:\Windows\Fonts`,
	"/Library/Fonts",
	"/System/Library/Fonts/Supplemental",
	"/usr/share/fonts/truetype/msttcorefonts",
	"/usr/share/fonts/truetype/dejavu",
}

// Límites del autoajuste.
const (
	tpTamMin     = 24   // tamaño mínimo al que puede bajar (px)
	tpMaxLineas  = 4    // máximo de líneas tras el salto automático
	tpAnchoRatio = 0.90 // el texto ocupa como máximo el 90% del ancho
	tpAltoRatio  = 0.30 // y como máximo el 30% del alto del video
	tpBorde      = 4    // grosor del borde negro (px)
	tpPadCaja    = 24   // relleno de la caja de fondo (px)
)

// Ajustes que se recuerdan mientras el programa está abierto.
var (
	TextoPantallaFuente = 0  // índice en tpFuentes (-1 = ruta propia)
	TextoPantallaRuta   = "" // ruta .ttf propia
	TextoPantallaColor  = "FFFFFF"
	TextoPantallaPos    = "bottom" // top | center | bottom
	TextoPantallaSize   = 72       // tamaño MÁXIMO (px)
	TextoPantallaCaja   = false
	TextoPantallaAuto   = true // autoajustar al ancho del video
)

func tpResolverFuente() (string, error) {
	if TextoPantallaFuente < 0 {
		if _, err := os.Stat(TextoPantallaRuta); err != nil {
			return "", fmt.Errorf("no existe la fuente: %s", TextoPantallaRuta)
		}
		return TextoPantallaRuta, nil
	}
	archivo := tpFuentes[TextoPantallaFuente].Archivo
	for _, d := range tpDirsFuentes {
		p := filepath.Join(d, archivo)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no encontré %s en las carpetas de fuentes del sistema", archivo)
}

// tpEscaparRuta prepara una ruta para usarla entre comillas simples
// dentro de un filtro de ffmpeg (ej: C\:/Windows/Fonts/impact.ttf).
func tpEscaparRuta(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	p = strings.ReplaceAll(p, ":", `\:`)
	return p
}

func tpListarVideos(entrada string) []string {
	info, err := os.Stat(entrada)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		return []string{entrada}
	}
	var out []string
	_ = filepath.WalkDir(entrada, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		n := strings.ToLower(d.Name())
		if strings.HasSuffix(n, ".mp4") && !strings.HasSuffix(n, "_texto.mp4") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func tpParseColor(s string) (string, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return "", false
	}
	if _, err := strconv.ParseUint(s, 16, 32); err != nil {
		return "", false
	}
	return strings.ToUpper(s), true
}

func tpExprY(pos string) string {
	switch pos {
	case "top":
		return "h*0.08"
	case "center":
		return "(h-text_h)/2"
	default:
		return "h-text_h-h*0.08"
	}
}

func tpNombrePos(pos string) string {
	switch pos {
	case "top":
		return "⬆️ arriba"
	case "center":
		return "⏺️ centro"
	}
	return "⬇️ abajo"
}

// ───────────────────── autoajuste de tamaño ─────────────────────

// tpMedidor devuelve el ancho en px que ocupa s con fontsize=100.
type tpMedidor func(s string) float64

// tpCrearMedidor mide con la fuente real (.ttf/.otf). Si no puede
// leerla (por ejemplo un .ttc), usa una estimación conservadora.
func tpCrearMedidor(fuente string) (tpMedidor, bool) {
	if data, err := os.ReadFile(fuente); err == nil {
		if f, err := opentype.Parse(data); err == nil {
			face, err := opentype.NewFace(f, &opentype.FaceOptions{
				Size:    100,
				DPI:     72,
				Hinting: font.HintingNone,
			})
			if err == nil {
				return func(s string) float64 {
					return float64(font.MeasureString(face, s)) / 64.0
				}, true
			}
		}
	}
	return func(s string) float64 {
		return float64(len([]rune(s))) * 100 * 0.62
	}, false
}

// tpDimensiones obtiene ancho y alto del video con ffprobe.
func tpDimensiones(v string) (int, int, bool) {
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height", "-of", "csv=p=0:s=x", v).Output()
	if err != nil {
		return 1080, 1920, false
	}
	partes := strings.Split(strings.TrimSpace(string(out)), "x")
	if len(partes) < 2 {
		return 1080, 1920, false
	}
	w, e1 := strconv.Atoi(strings.TrimSpace(partes[0]))
	h, e2 := strconv.Atoi(strings.TrimSpace(partes[1]))
	if e1 != nil || e2 != nil || w <= 0 || h <= 0 {
		return 1080, 1920, false
	}
	return w, h, true
}

// tpEnvolver parte el texto en líneas que quepan en maxW (px) con el
// tamaño dado. Respeta los saltos manuales. cabe=false si alguna
// palabra suelta es más ancha que maxW.
func tpEnvolver(texto string, size int, maxW float64, medir tpMedidor) ([]string, bool) {
	var lineas []string
	cabe := true
	escala := float64(size) / 100.0
	for _, manual := range strings.Split(texto, "\n") {
		palabras := strings.Fields(manual)
		if len(palabras) == 0 {
			lineas = append(lineas, "")
			continue
		}
		actual := ""
		for _, p := range palabras {
			if medir(p)*escala > maxW {
				cabe = false
			}
			if actual == "" {
				actual = p
				continue
			}
			prueba := actual + " " + p
			if medir(prueba)*escala > maxW {
				lineas = append(lineas, actual)
				actual = p
			} else {
				actual = prueba
			}
		}
		lineas = append(lineas, actual)
	}
	return lineas, cabe
}

// tpAjustar busca el mayor tamaño (≤ maxSize) con el que el texto cabe
// en el video, partiéndolo en líneas si hace falta. Devuelve el texto
// ya envuelto, el tamaño elegido y si pudo cumplir todos los límites.
func tpAjustar(texto string, w, h, maxSize int, caja bool, medir tpMedidor) (string, int, bool) {
	pad := 0
	if caja {
		pad = tpPadCaja
	}
	maxW := float64(w)*tpAnchoRatio - float64(2*tpBorde+2*pad)
	maxH := float64(h) * tpAltoRatio

	for size := maxSize; size >= tpTamMin; size -= 2 {
		lineas, cabe := tpEnvolver(texto, size, maxW, medir)
		alto := float64(len(lineas)) * float64(size) * 1.25
		if cabe && len(lineas) <= tpMaxLineas && alto <= maxH {
			return strings.Join(lineas, "\n"), size, true
		}
	}
	size := tpTamMin
	if maxSize < size {
		size = maxSize
	}
	lineas, _ := tpEnvolver(texto, size, maxW, medir)
	return strings.Join(lineas, "\n"), size, false
}

func tpFiltro(fuente, archivoTxt string, size int, inicio, fin float64) string {
	filtro := fmt.Sprintf(
		"drawtext=fontfile='%s':textfile='%s':expansion=none:fontsize=%d:fontcolor=0x%s"+
			":borderw=%d:bordercolor=black:line_spacing=%d:x=(w-text_w)/2:y=%s",
		tpEscaparRuta(fuente), tpEscaparRuta(archivoTxt), size, TextoPantallaColor,
		tpBorde, size/6, tpExprY(TextoPantallaPos))
	if TextoPantallaCaja {
		filtro += fmt.Sprintf(":box=1:boxcolor=black@0.55:boxborderw=%d", tpPadCaja)
	}
	if fin > 0 {
		filtro += fmt.Sprintf(":enable='between(t,%.2f,%.2f)'", inicio, fin)
	} else if inicio > 0 {
		filtro += fmt.Sprintf(":enable='gte(t,%.2f)'", inicio)
	}
	return filtro
}

// doTextoPantalla pide texto, fuente, color, posición y tamaño, y lo
// quema en uno o varios videos con ffmpeg (drawtext).
func doTextoPantalla(outDir string) bool {
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "🔤 Texto en pantalla"))
	fmt.Println(ui.Col(ui.Gray, "  Usa | para separar líneas. Vacío = mantener el valor actual."))
	fmt.Println()

	// 1) Origen
	entrada := limpiarRuta(ui.Ask("Video o carpeta (vacío = " + outDir + "/)"))
	if entrada == "" {
		entrada = outDir
	}
	videos := tpListarVideos(entrada)
	if len(videos) == 0 {
		ui.ErrLn("No encontré videos .mp4 en: " + entrada)
		return false
	}
	fmt.Printf("  %d video(s) encontrados\n\n", len(videos))

	// 2) Texto
	texto := strings.TrimSpace(ui.Ask("Texto a mostrar"))
	if texto == "" {
		ui.ErrLn("Texto vacío")
		return false
	}
	texto = strings.ReplaceAll(texto, "|", "\n")

	// 3) Fuente
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "  Fuente:"))
	for i, f := range tpFuentes {
		marca := " "
		if i == TextoPantallaFuente {
			marca = "●"
		}
		fmt.Printf("  %s %d) %s\n", marca, i+1, f.Nombre)
	}
	marca := " "
	if TextoPantallaFuente < 0 {
		marca = "●"
	}
	fmt.Printf("  %s 0) Otra (ruta a un archivo .ttf)\n", marca)
	if op := ui.Ask("Elige fuente"); op != "" {
		n, err := strconv.Atoi(op)
		switch {
		case err != nil:
			ui.WarnLn("Opción inválida, se mantiene la fuente actual")
		case n == 0:
			ruta := limpiarRuta(ui.Ask("Ruta al .ttf"))
			if ruta != "" {
				TextoPantallaRuta = ruta
				TextoPantallaFuente = -1
			}
		case n >= 1 && n <= len(tpFuentes):
			TextoPantallaFuente = n - 1
		default:
			ui.WarnLn("Opción inválida, se mantiene la fuente actual")
		}
	}
	fuente, err := tpResolverFuente()
	if err != nil {
		ui.ErrLn(err.Error())
		return false
	}

	// 4) Color
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "  Color:"))
	for i, c := range tpColores {
		fmt.Printf("    %d) %-9s #%s\n", i+1, c.Nombre, c.Hex)
	}
	if op := ui.Ask("Elige 1-8 o escribe un hex (#RRGGBB)"); op != "" {
		if n, err := strconv.Atoi(op); err == nil && n >= 1 && n <= len(tpColores) {
			TextoPantallaColor = tpColores[n-1].Hex
		} else if hex, ok := tpParseColor(op); ok {
			TextoPantallaColor = hex
		} else {
			ui.WarnLn("Color inválido, se mantiene el actual")
		}
	}

	// 5) Posición
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "  Posición:  1) arriba   2) centro   3) abajo"))
	switch ui.Ask("Elige 1-3 (actual: " + tpNombrePos(TextoPantallaPos) + ")") {
	case "1":
		TextoPantallaPos = "top"
	case "2":
		TextoPantallaPos = "center"
	case "3":
		TextoPantallaPos = "bottom"
	}

	// 6) Tamaño, autoajuste y caja
	if op := ui.Ask(fmt.Sprintf("Tamaño máximo en px (actual: %d)", TextoPantallaSize)); op != "" {
		if n, err := strconv.Atoi(op); err == nil && n >= 10 && n <= 400 {
			TextoPantallaSize = n
		} else {
			ui.WarnLn("Tamaño inválido, se mantiene el actual")
		}
	}
	estadoAuto := "no"
	if TextoPantallaAuto {
		estadoAuto = "sí"
	}
	if op := strings.ToLower(ui.Ask("¿Autoajustar al ancho del video? (s/n, actual: " + estadoAuto + ")")); op != "" {
		TextoPantallaAuto = op == "s" || op == "si" || op == "sí" || op == "y"
	}
	if op := strings.ToLower(ui.Ask("¿Fondo oscuro detrás del texto? (s/n, vacío = mantener)")); op != "" {
		TextoPantallaCaja = op == "s" || op == "si" || op == "sí" || op == "y"
	}

	// 7) Tiempo
	inicio := parseTS(ui.Ask("Segundo de inicio (vacío = 0)"), 0)
	fin := parseTS(ui.Ask("Segundo final (vacío = hasta el final)"), 0)

	// Medidor con la fuente real (solo si se autoajusta)
	var medir tpMedidor
	if TextoPantallaAuto {
		var exacto bool
		medir, exacto = tpCrearMedidor(fuente)
		if !exacto {
			ui.WarnLn("No pude leer la fuente para medirla; uso una estimación (puede quedar algo más pequeño)")
		}
	}

	// Archivo temporal con el texto (evita problemas de escape en ffmpeg)
	tmpTxt := filepath.Join(outDir, "_texto_tmp.txt")
	defer os.Remove(tmpTxt)

	// 8) Procesar
	fmt.Println()
	ok := 0
	for i, v := range videos {
		ext := filepath.Ext(v)
		salida := strings.TrimSuffix(v, ext) + "_texto.mp4"
		fmt.Printf("  [%d/%d] %s\n", i+1, len(videos), filepath.Base(v))

		contenido := texto
		size := TextoPantallaSize
		if TextoPantallaAuto {
			w, h, okDim := tpDimensiones(v)
			if !okDim {
				ui.WarnLn("No pude leer la resolución con ffprobe; asumo 1080x1920")
			}
			var cabe bool
			contenido, size, cabe = tpAjustar(texto, w, h, TextoPantallaSize, TextoPantallaCaja, medir)
			if size < TextoPantallaSize {
				fmt.Printf("      ↳ tamaño ajustado a %dpx (%dx%d)\n", size, w, h)
			}
			if !cabe {
				ui.WarnLn("El texto es muy largo: llegó al tamaño mínimo y puede no caber del todo")
			}
		}

		if err := os.WriteFile(tmpTxt, []byte(contenido), 0644); err != nil {
			ui.ErrLn("escribiendo texto temporal: " + err.Error())
			continue
		}
		filtro := tpFiltro(fuente, tmpTxt, size, inicio, fin)

		cmd := exec.Command("ffmpeg", "-y", "-i", v,
			"-vf", filtro,
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "18",
			"-pix_fmt", "yuv420p", "-c:a", "copy", salida)
		out, err := cmd.CombinedOutput()
		if err != nil {
			lineas := strings.Split(strings.TrimSpace(string(out)), "\n")
			if len(lineas) > 6 {
				lineas = lineas[len(lineas)-6:]
			}
			ui.ErrLn("ffmpeg falló:\n" + strings.Join(lineas, "\n"))
			continue
		}
		ui.OKLn("→ " + salida)
		ok++
	}

	if ok == 0 {
		return false
	}
	ui.OKLn(fmt.Sprintf("Listo: %d/%d video(s) con texto", ok, len(videos)))
	return true
}