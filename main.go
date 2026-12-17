package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var regionNames = map[string]map[string]string{
	"en": {"neck": "Neck", "shoulders": "Shoulders", "upper_back": "Upper back", "lower_back": "Lower back", "hips": "Hips", "knees": "Knees", "wrists": "Wrists"},
	"pt": {"neck": "Pescoço", "shoulders": "Ombros", "upper_back": "Costas superiores", "lower_back": "Lombar", "hips": "Quadril", "knees": "Joelhos", "wrists": "Punhos"},
	"es": {"neck": "Cuello", "shoulders": "Hombros", "upper_back": "Espalda alta", "lower_back": "Espalda baja", "hips": "Caderas", "knees": "Rodillas", "wrists": "Muñecas"},
}

var cliText = map[string]map[string]string{
	"en": {
		"title": "ARA 1132 — Posture Diary (demo, reference 2026-12-17)",
		"mean":  "mean", "max": "max", "trend": "trend", "entries": "entries",
		"highdays": "high days", "persistent": "PERSISTENT",
		"improving": "improving", "stable": "stable", "worsening": "worsening",
		"summary":                  "%d entries · %d days recorded · longest streak %d days · overall mean %.2f · most affected: %s\n",
		"signal_seek_professional": "Signal: high discomfort persisted on several days — consider seeing a health professional. (Personal record only, not a diagnosis.)",
		"signal_monitor":           "Signal: high discomfort recorded — keep an eye on it and note what helps.",
		"signal_keep_recording":    "Signal: no persistence pattern — keep recording.",
	},
	"pt": {
		"title": "ARA 1132 — Diário de Postura (demo, referência 2026-12-17)",
		"mean":  "média", "max": "máx", "trend": "tendência", "entries": "registros",
		"highdays": "dias altos", "persistent": "PERSISTENTE",
		"improving": "melhorando", "stable": "estável", "worsening": "piorando",
		"summary":                  "%d registros · %d dias registrados · maior sequência %d dias · média geral %.2f · região mais afetada: %s\n",
		"signal_seek_professional": "Sinal: desconforto alto persistiu por vários dias — considere procurar um profissional de saúde. (Registro pessoal, não é diagnóstico.)",
		"signal_monitor":           "Sinal: desconforto alto registrado — observe e anote o que ajuda.",
		"signal_keep_recording":    "Sinal: sem padrão de persistência — continue registrando.",
	},
	"es": {
		"title": "ARA 1132 — Diario de Postura (demo, referencia 2026-12-17)",
		"mean":  "media", "max": "máx", "trend": "tendencia", "entries": "registros",
		"highdays": "días altos", "persistent": "PERSISTENTE",
		"improving": "mejorando", "stable": "estable", "worsening": "empeorando",
		"summary":                  "%d registros · %d días registrados · racha más larga %d días · media general %.2f · región más afectada: %s\n",
		"signal_seek_professional": "Señal: la molestia alta persistió varios días — considera consultar a un profesional de salud. (Registro personal, no es un diagnóstico.)",
		"signal_monitor":           "Señal: molestia alta registrada — obsérvala y anota qué ayuda.",
		"signal_keep_recording":    "Señal: sin patrón de persistencia — sigue registrando.",
	},
}

func printSummary(s Summary, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	for _, r := range s.Regions {
		line := fmt.Sprintf("- %-18s %s %5.2f  %s %4.1f  %s %+0.2f (%s)  %2d %s  %d %s",
			regionNames[lang][r.Region], t["mean"], r.Mean, t["max"], r.Max,
			t["trend"], r.Trend, t[r.Direction], r.Count, t["entries"], r.HighDays, t["highdays"])
		if r.Persistent {
			line += "  ⚠ " + t["persistent"]
		}
		fmt.Println(line)
	}
	fmt.Printf(t["summary"], s.Count, s.Days, s.Streak, s.OverallMean, regionNames[lang][s.MostAffected])
	fmt.Println(t["signal_"+s.Signal])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func positional(args []string) []string {
	out := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	pos := positional(args)
	cmd := "demo"
	if len(pos) > 0 {
		cmd = pos[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1132 " + Version)
	case "demo":
		s, err := Analyze(DemoRecords())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(pos) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1132 analyze exemplo/registros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(pos[1])
		if err != nil {
			fail(err)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		s, err := Analyze(req.all())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(pos) > 1 {
			out = pos[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRecords())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
