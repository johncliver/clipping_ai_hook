package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"clipping_ia_hook/internal/ui"
)

func main() {
	outDir := "procesados"
	if err := os.MkdirAll(outDir, 0755); err != nil {
		ui.ErrLn("creando " + outDir + ": " + err.Error())
		return
	}

	sourcePath := filepath.Join(outDir, "source.txt")
	var source string
	if data, err := os.ReadFile(sourcePath); err == nil {
		source = strings.TrimSpace(string(data))
	}
	if source == "" {
		source = ui.Ask("Ruta al video o URL de YouTube")
		_ = os.WriteFile(sourcePath, []byte(source), 0644)
	}

	imprimirCabecera(source, outDir)

	for {
		imprimirMenu()
		opt := strings.ToLower(ui.Ask("Elige una opción"))

		switch opt {

		// ───────── 🚀 PIPELINE ─────────
		case "1":
			doTranscribe(source, outDir)
		case "2":
			if doFaces(source, outDir) {
				chainFrom(3, source, outDir)
			}
		case "3":
			if doText(source, outDir) {
				chainFrom(4, source, outDir)
			}
		case "4":
			if doPrompt(outDir) {
				chainFrom(5, source, outDir)
			}
		case "5":
			if doDeepSeek(outDir) {
				chainFrom(6, source, outDir)
			}
		case "6":
			doClips(source, outDir)
		case "7":
			if !doTranscribe(source, outDir) {
				break
			}
			if !doFaces(source, outDir) {
				break
			}
			if !doText(source, outDir) {
				break
			}
			if !doPrompt(outDir) {
				break
			}
			if !doDeepSeek(outDir) {
				break
			}
			doClips(source, outDir)

		// ───────── 🛠️ HERRAMIENTAS DE EDICIÓN ─────────
		case "8":
			doVertical(outDir)
		case "9":
			doMusicVideo(outDir)
		case "10":
			doSubtitulosSolo(outDir)
		case "11":
			doTextoPantalla(outDir)
		case "12":
			doWatermark(outDir)
		case "13":
			doChromaWatermark(outDir)
		case "14":
			doEndCard(outDir)
		case "15":
			doEndVideo(outDir)

		// ───────── 🎬 CROP Y FORMATO ─────────
		case "16":
			configurarPlataforma()
		case "17":
			SeguirTexto = !SeguirTexto
			if SeguirTexto {
				ui.OKLn("Crop ahora SIGUE texto en pantalla (además de caras)")
			} else {
				fmt.Println(ui.Col(ui.Gray, "  ⏹️  Crop ahora solo sigue caras (no persigue texto)"))
			}
		case "18":
			CropHibrido = !CropHibrido
			if CropHibrido {
				ui.OKLn("Crop HÍBRIDO ON: cara → 9:16, sin cara → 4:5 + blur")
			} else {
				fmt.Println(ui.Col(ui.Gray, "  ⏹️  Crop 9:16 puro (siempre siguiendo caras)"))
			}
		case "19":
			configurarCropHorizontal()
		case "20":
			configurarTamanoVertical()

		// ───────── 🎨 ESTILO Y FINALES ─────────
		case "21":
			configurarSubtitulos()
		case "22":
			configurarEndCard()
		case "23":
			configurarEndVideo(outDir)

		// ───────── ⚙️ SISTEMA ─────────
		case "24":
			showStatus(outDir)
		case "25":
			source = ui.Ask("Nueva ruta/URL")
			_ = os.WriteFile(sourcePath, []byte(source), 0644)
			ui.OKLn("Origen actualizado → " + source)
		case "0", "q", "salir":
			fmt.Println()
			fmt.Println(ui.Col(ui.Cyan, "  👋  Adiós"))
			fmt.Println()
			return

		default:
			ui.ErrLn("Opción inválida: " + opt)
		}
	}
}
