package style

import "fmt"

const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Dim    = "\033[2m"
	Italic = "\033[3m"

	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BgRed    = "\033[41m"
	BgGreen  = "\033[42m"
	BgYellow = "\033[43m"
	BgBlue   = "\033[44m"
	BgCyan   = "\033[46m"
)

func S(text, color string) string {
	return color + text + Reset
}

func B(text string) string  { return Bold + text + Reset }
func D(text string) string  { return Dim + text + Reset }
func I(text string) string  { return Italic + text + Reset }

func R(text string) string  { return Red + text + Reset }
func G(text string) string  { return Green + text + Reset }
func Y(text string) string  { return Yellow + text + Reset }
func Bb(text string) string { return Blue + text + Reset }
func M(text string) string  { return Magenta + text + Reset }
func C(text string) string  { return Cyan + text + Reset }
func W(text string) string  { return White + text + Reset }

func Ok(text string) string {
	return " " + G("✔") + " " + text
}

func Fail(text string) string {
	return " " + R("✘") + " " + text
}

func Warn(text string) string {
	return " " + Y("⚠") + " " + text
}

func Info(text string) string {
	return " " + C("▶") + " " + text
}

func Question(text string) string {
	return " " + C("?") + " " + B(text)
}

func Section(text string) string {
	return C(Bold) + text + Reset
}

func Header(text string) {
	fmt.Println()
	fmt.Println("  " + C(Bold+"═══════════════════════════════════════════════") + Reset)
	fmt.Println("  " + C(Bold+"  " + text) + Reset)
	fmt.Println("  " + C(Bold+"═══════════════════════════════════════════════") + Reset)
	fmt.Println()
}

func SubHeader(text string) {
	fmt.Println()
	fmt.Println("  " + C("── " + Bold + text + Reset + C(" ──")))
	fmt.Println()
}

func Separator() {
	fmt.Println("  " + D("─────────────────────────────────────"))
}

func Box(title string, lines ...string) {
	fmt.Println("  " + C("┌── " + Bold + title + Reset + C(" ─────────────────────────────────┐")))
	for _, l := range lines {
		fmt.Println("  " + C("│") + "  " + l + "  " + C("│"))
	}
	fmt.Println("  " + C("└─────────────────────────────────────────────────┘"))
}

func Progress(current, total int, label string) {
	fmt.Println()
	fmt.Printf("  %s [%d/%d] %s\n", C(Bold+"→"), current, total, B(label))
}

func MenuItem(index int, label string) string {
	if index == 0 {
		return fmt.Sprintf("  %s  %s", D("0."), D(label))
	}
	num := C(fmt.Sprintf("%3d.", index))
	return fmt.Sprintf("  %s  %s", num, label)
}

func TwoColumns(items []string) string {
	col1 := items[:len(items)/2]
	col2 := items[len(items)/2:]
	result := ""
	for i, left := range col1 {
		right := ""
		if i < len(col2) {
			right = col2[i]
		}
		result += fmt.Sprintf("  %-36s %s\n", left, right)
	}
	return result
}
