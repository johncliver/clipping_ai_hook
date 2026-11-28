package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"clipping_ia_hook/internal/ui"
)

// Colores extra para distinguir secciones (códigos ANSI).
const (
	colMagenta = "\x1b[35m"
	colBlue    = "\x1b[34m"
	colOrange  = "\x1b[38;5;208m"
)

func imprimirCabecera(source, outDir string) {
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "════════════════════════════════════════════════════════"))
	fmt.Println("  " + ui.B("✂️  Clipping IA Hook"))
	fmt.Println()
	fmt.Println("  " + ui.D("📂 Origen:  ") + ui.Col(ui.White, source))
	fmt.Println("  " + ui.D("📁 Salida:  ") + ui.Col(ui.White, outDir+"/"))
	fmt.Println("  " + ui.D("📱 Plataforma: ") + ui.Col(ui.White, plataformaActual.Nombre()))
	fmt.Println("  " + ui.D("🔧 Seguir texto: ") + ui.Estado(SeguirTexto))
	fmt.Println("  " + ui.D("🎬 Crop híbrido: ") + ui.Estado(CropHibrido))
	fmt.Println("  " + ui.D("🖼️  End card:") + " " + estadoEndCard())
	fmt.Println("  " + ui.D("🎞️  End video:") + " " + estadoEndVideo())
	fmt.Println("  " + ui.D("📝 Subtítulos:") + " " + estadoSubtitulos())
	fmt.Println(ui.Col(ui.Cyan, "════════════════════════════════════════════════════════"))
}

func estadoEndCard() string {
	if EndCardImagen == "" {
		return ui.Col(ui.Gray, "OFF")
	}
	return ui.Col(ui.Green+ui.Bold, fmt.Sprintf("ON · %.1fs · %s",
		EndCardDuracion, filepath.Base(EndCardImagen)))
}

func estadoSubtitulos() string {
	icono := "⬇️"
	switch SubsPosicion {
	case "top":
		icono = "⬆️"
	case "center":
		icono = "⏺️"
	}
	return fmt.Sprintf("%s %s · %dpx · %dpt",
		icono, SubsPosicion, SubsMargenV, SubsTamaño)
}

// ───────────────────────── helpers del menú ─────────────────────────

func menuSeccion(color, icono, titulo string) {
	fmt.Println()
	fmt.Println("  " + ui.Col(color+ui.Bold, "┏━ "+icono+"  "+titulo))
}

func menuCierre(color string) {
	fmt.Println("  " + ui.Col(color, "┗"+strings.Repeat("━", 50)))
}

// menuFila imprime una opción: ┃  7 › Texto   extra
func menuFila(color, num, texto, extra string) {
	linea := "  " + ui.Col(color, "┃") + "  " +
		ui.Col(color+ui.Bold, fmt.Sprintf("%2s", num)) +
		ui.Col(ui.Dim, " ›") + " " +
		ui.Col(ui.White, fmt.Sprintf("%-38s", texto))
	if extra != "" {
		linea += " " + extra
	}
	fmt.Println(linea)
}

// filaAccion: paso del pipeline con el archivo que produce.
func filaAccion(color, num, accion, archivo string) {
	menuFila(color, num, accion, ui.Col(ui.Dim, "→ ")+ui.Col(ui.Gray, archivo))
}

// ───────────────────────────── menú ─────────────────────────────

func imprimirMenu() {
	// 🚀 PIPELINE
	menuSeccion(ui.Green, "🚀", "PIPELINE")
	filaAccion(ui.Green, "1", "Transcribir / importar", "transcripcion.json")
	filaAccion(ui.Green, "2", "Caras", "caras.json")
	filaAccion(ui.Green, "3", "Texto en pantalla (detección)", "texto.json")
	filaAccion(ui.Green, "4", "Prompt", "prompt_deepseek.txt")
	filaAccion(ui.Green, "5", "DeepSeek", "respuesta_deepseek.txt")
	filaAccion(ui.Green, "6", "Generar clips", "clip_XX.mp4")
	menuFila(ui.Green, "7", "Pipeline completo", ui.Col(ui.Green+ui.Bold, "1→2→3→4→5→6"))
	menuCierre(ui.Green)

	// 🛠️ HERRAMIENTAS DE EDICIÓN
	menuSeccion(ui.Cyan, "🛠️ ", "HERRAMIENTAS DE EDICIÓN")
	menuFila(ui.Cyan, "8", "Horizontal → Vertical", ui.Col(ui.Gray, "1080x1920"))
	menuFila(ui.Cyan, "9", "Crear video con música/audio", "")
	menuFila(ui.Cyan, "10", "Subtítulos .ass desde transcripción", "")
	menuFila(ui.Cyan, "11", "Texto en pantalla (color/fuente/posición)", "")
	menuFila(ui.Cyan, "12", "Marca de agua a clips/videos", "")
	menuFila(ui.Cyan, "13", "Marca de agua verde (chroma)", "")
	menuFila(ui.Cyan, "14", "Añadir end card a clips existentes", "")
	menuFila(ui.Cyan, "15", "Añadir end video a clips existentes", "")
	menuCierre(ui.Cyan)

	// 🎬 CROP Y FORMATO
	menuSeccion(colMagenta, "🎬", "CROP Y FORMATO")
	menuFila(colMagenta, "16", "Plataforma de destino", ui.Col(ui.Gray, plataformaActual.Nombre()))
	menuFila(colMagenta, "17", "Seguir texto en crop", ui.Estado(SeguirTexto))
	menuFila(colMagenta, "18", "Crop híbrido (cara/blur)", ui.Estado(CropHibrido))
	menuFila(colMagenta, "19", "Tamaño crop horizontal (blur)", ui.Col(ui.Gray, CropHorizontalPreset))
	menuFila(colMagenta, "20", "Tamaño de salida (vertical)", ui.Col(ui.Gray, TamanoVerticalPreset))
	menuCierre(colMagenta)

	// 🎨 ESTILO Y FINALES
	menuSeccion(colOrange, "🎨", "ESTILO Y FINALES")
	menuFila(colOrange, "21", "Posición de subtítulos", ui.Estado(SubsPosicion != "bottom"))
	menuFila(colOrange, "22", "End card en clips", ui.Estado(EndCardImagen != ""))
	menuFila(colOrange, "23", "End video en clips", ui.Estado(EndVideoPath != ""))
	menuCierre(colOrange)

	// ⚙️ SISTEMA
	menuSeccion(colBlue, "⚙️ ", "SISTEMA")
	menuFila(colBlue, "24", "Ver estado", "")
	menuFila(colBlue, "25", "Cambiar origen", "")
	menuFila(ui.Red, "0", "Salir", "")
	menuCierre(colBlue)
	fmt.Println()
}

// configurarPlataforma cambia el tope duro de duración por clip.
func configurarPlataforma() {
	fmt.Println()
	fmt.Println(ui.Col(ui.Cyan, "📱 Plataforma de destino"))
	fmt.Println(ui.Col(ui.Gray, "  Afecta al tope duro de duración por clip y al rango ideal."))
	fmt.Println()
	for i, p := range []Plataforma{PlataformaYouTube, PlataformaReels, PlataformaLarga} {
		marca := " "
		if p == plataformaActual {
			marca = "●"
		}
		fmt.Printf("  %s %d) %-24s  (máx %.0fs, ideal 30-%.0fs)\n",
			marca, i+1, p.Nombre(), p.MaxSeg(), p.IdealSeg())
	}
	fmt.Println()
	op := ui.Ask("Elige 1-3 (vacío = mantener)")
	if op == "" {
		return
	}
	switch op {
	case "1":
		plataformaActual = PlataformaYouTube
	case "2":
		plataformaActual = PlataformaReels
	case "3":
		plataformaActual = PlataformaLarga
	default:
		ui.ErrLn("Opción inválida")
		return
	}
	ui.OKLn("Plataforma → " + plataformaActual.Nombre())
	ui.WarnLn("Aplica a prompts/clips que se generen a partir de ahora")
}
