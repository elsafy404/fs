package prompts

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"flutter_scaffolder/internal/style"
)

var reader = bufio.NewReader(os.Stdin)

func ReadLine() string {
	line, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\n\r")
}

func colorIndex(i int) string {
	colors := []string{style.Cyan, style.Green, style.Yellow, style.Magenta, style.Blue, style.Red}
	c := colors[i%len(colors)]
	return c
}

func AskForProjectName() string {
	fmt.Print("  " + style.Question("Enter project name") + " " + style.D("(snake_case): ") + " ")
	name := ReadLine()
	if name == "" {
		fmt.Println("  " + style.Warn("Using default: my_app"))
		return "my_app"
	}
	return name
}

func AskForProjectType() string {
	style.SubHeader("Project Type")
	items := []string{"App", "Plugin", "Package"}
	for i, item := range items {
		fmt.Println(style.MenuItem(i+1, style.S(item, colorIndex(i))))
	}
	fmt.Print("\n  " + style.D("Choice") + " " + style.D("(1-3, default: 1): ") + " ")

	choice := ReadLine()
	if choice == "" {
		choice = "1"
	}

	switch strings.ToLower(choice) {
	case "1", "app":
		return "app"
	case "2", "plugin":
		return "plugin"
	case "3", "package":
		return "package"
	default:
		fmt.Println("  " + style.Warn("Invalid, using: App"))
		return "app"
	}
}

var platformNames = []string{"android", "ios", "web", "windows", "macos", "linux"}
var platformMap = map[string]string{
	"android": "android", "ios": "ios", "web": "web",
	"windows": "windows", "macos": "macos", "linux": "linux",
}

func AskForPlatforms() string {
	style.SubHeader("Target Platforms")
	for i, p := range platformNames {
		fmt.Println(style.MenuItem(i+1, style.S(p, colorIndex(i))))
	}
	fmt.Print("\n  " + style.D("e.g. 1,2,3 or android,ios,web") + "\n  " + style.D("Default: ") + "android,ios" + " → ")
	input := ReadLine()
	if input == "" {
		fmt.Println("\n  " + style.Ok("Selected: android, ios"))
		return "android,ios"
	}

	seen := make(map[string]bool)
	var selected []string

	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		var plat string
		if idx, err := strconv.Atoi(part); err == nil && idx >= 1 && idx <= 6 {
			plat = platformNames[idx-1]
		} else if p, ok := platformMap[strings.ToLower(part)]; ok {
			plat = p
		} else {
			continue
		}

		if !seen[plat] {
			seen[plat] = true
			selected = append(selected, plat)
		}
	}

	if len(selected) == 0 {
		fmt.Println("\n  " + style.Warn("No valid selection, using: android, ios"))
		return "android,ios"
	}

	fmt.Println("\n  " + style.Ok("Selected: "+strings.Join(selected, ", ")))
	return strings.Join(selected, ",")
}

const (
	ActionRun       = 1
	ActionFeature   = 2
	ActionComponent = 3
	ActionBrowse    = 4
	ActionExit      = 5
)

var actionLabels = map[int]string{
	ActionRun:       "Run project",
	ActionFeature:   "Add a feature (scaffold)",
	ActionComponent: "Add enterprise component",
	ActionBrowse:    "Browse files",
	ActionExit:      "Exit",
}

var actionColors = map[int]string{
	ActionRun:       style.Green,
	ActionFeature:   style.Cyan,
	ActionComponent: style.Magenta,
	ActionBrowse:    style.Yellow,
	ActionExit:      style.Red,
}

func AskMainAction() int {
	fmt.Println()
	fmt.Println("  " + style.C(style.Bold+"┌── Main Menu ───────────────────────────┐") + style.Reset)
	for i := 1; i <= 5; i++ {
		label := actionLabels[i]
		c := actionColors[i]
		bullet := "○"
		if i == 5 {
			bullet = "●"
		}
		fmt.Printf("  %s %s %s\n", style.C("│"), style.S(bullet+"  "+strconv.Itoa(i)+". ", c), style.B(label))
	}
	fmt.Println("  " + style.C(style.Bold+"└─────────────────────────────────────────┘") + style.Reset)
	fmt.Print("  " + style.D("Choice (1-5, default: 5): ") + " ")

	choice := ReadLine()
	choice = strings.TrimSpace(choice)

	switch choice {
	case "1", "run":
		return ActionRun
	case "2", "feature", "add":
		return ActionFeature
	case "3", "component", "enterprise":
		return ActionComponent
	case "4", "browse", "files":
		return ActionBrowse
	default:
		return ActionExit
	}
}

const (
	CompBack          = 0
	CompErrorHandling = 1
	CompDarkMode      = 2
	CompPermissions   = 3
	CompSecretStorage = 4
	CompPlatformSvc   = 5
	CompImageCache    = 6
	CompAppUpdate     = 7
	CompShare         = 8
	CompConnectivity  = 9
	CompBiometric     = 10
	CompInAppReview   = 11
	CompNotifications = 12
	CompFilePicker    = 13
	CompApiCache      = 14
	CompDeepLink      = 15
	CompAuth          = 16
	CompNetworkLogger = 17
	CompHaptic        = 18
	CompPaginatedList = 19
	CompRefreshable   = 20
	CompStateWidgets  = 21
	CompDebouncer     = 22
	CompFormValidator = 23
	CompSplashScreen   = 24
	CompLocalization   = 25
	CompResponsiveLayout = 26
)

type compDef struct {
	index int
	label string
	desc  string
}

func AskEnterpriseComponent() int {
	fmt.Println()
	fmt.Println("  " + style.C(style.Bold+"╔══════════════════════════════════════════════════════════╗") + style.Reset)
	fmt.Println("  " + style.C(style.Bold+"║                     ENTERPRISE COMPONENTS                    ║") + style.Reset)
	fmt.Println("  " + style.C(style.Bold+"╚══════════════════════════════════════════════════════════╝") + style.Reset)

	services := []compDef{
		{1, "Error Handling", "AppError + RetryInterceptor"},
		{2, "Dark Mode", "ThemeProvider + SharedPrefs"},
		{3, "Permissions Framework", "manager + provider + UI"},
		{4, "Secret Storage", "flutter_secure_storage"},
		{5, "Platform Service", "open_filex"},
		{6, "Image Cache", "cached_network_image"},
		{7, "App Update Manager", "version check + store link"},
		{8, "Share Service", "share_plus"},
		{9, "Connectivity Monitor", "connectivity_plus"},
		{10, "Biometric Auth", "local_auth"},
		{11, "In-App Review", "in_app_review"},
		{12, "Local Notifications", "flutter_local_notifications"},
		{13, "File Picker", "file_picker"},
		{14, "API Cache Service", "in-memory TTL"},
		{15, "Deep Link Service", "app_links"},
	}
	auth := []compDef{
		{16, "Auth Service + Token Interceptor", "needs Secret Storage"},
	}
	interceptors := []compDef{
		{17, "Network Logger Interceptor", "Dio debug"},
	}
	widgets := []compDef{
		{18, "Haptic Feedback", ""},
		{19, "Paginated List", "infinite scroll"},
		{20, "Pull-to-Refresh Widget", ""},
		{21, "State Widgets", "Empty/Error/Loading"},
		{22, "Debouncer Utility", ""},
		{23, "Form Validator Mixin", ""},
		{24, "Splash Screen", ""},
	}
	smartFeatures := []compDef{
		{25, "Localization (L10n)", "ARB-based multi-language"},
		{26, "Responsive Layout", "Mobile + Tablet/Web"},
	}

	sections := []struct {
		title string
		items []compDef
		color string
	}{
		{"Services", services, style.Cyan},
		{"Auth", auth, style.Magenta},
		{"Interceptors", interceptors, style.Yellow},
		{"Widgets & Utilities", widgets, style.Green},
		{"Smart Features", smartFeatures, style.Blue},
	}

	for _, sec := range sections {
		fmt.Println()
		fmt.Println("  " + style.S(style.Bold+sec.title, sec.color))
		// Two-column layout
		half := (len(sec.items) + 1) / 2
		for i := 0; i < half; i++ {
			left := sec.items[i]
			leftStr := fmt.Sprintf("%s  %s", style.S(fmt.Sprintf("%2d.", left.index), style.Dim), style.B(left.label))
			if left.desc != "" {
				leftStr += " " + style.D("("+left.desc+")")
			}
			rightStr := ""
			ri := i + half
			if ri < len(sec.items) {
				right := sec.items[ri]
				rightStr = fmt.Sprintf("%s  %s", style.S(fmt.Sprintf("%2d.", right.index), style.Dim), style.B(right.label))
				if right.desc != "" {
					rightStr += " " + style.D("("+right.desc+")")
				}
			}
			fmt.Printf("  %-55s %s\n", leftStr, rightStr)
		}
	}

	fmt.Println()
	fmt.Println("  " + style.D("──────────────────────────────────────────────────────────"))
	fmt.Println("  " + style.S("  0.", style.Dim) + "  " + style.D("Back"))
	fmt.Println("  " + style.D("──────────────────────────────────────────────────────────"))
	fmt.Print("  " + style.D("Choice (0-26, default: 0): ") + " ")

	choice := ReadLine()
	choice = strings.TrimSpace(choice)
	if choice == "" {
		return CompBack
	}
	if idx, err := strconv.Atoi(choice); err == nil && idx >= 0 && idx <= 26 {
		return idx
	}
	return CompBack
}

func AskFlavorSelection(flavors []string) string {
	fmt.Println()
	fmt.Println("  " + style.Question("Select flavor"))
	for i, f := range flavors {
		fmt.Println(style.MenuItem(i+1, style.S(f, colorIndex(i))))
	}
	fmt.Println(style.MenuItem(len(flavors)+1, style.D("Default (main.dart)")))
	fmt.Print("\n  " + style.D("Choice") + " " + style.D(fmt.Sprintf("(1-%d, default: %d): ", len(flavors)+1, len(flavors)+1)) + " ")

	choice := ReadLine()
	choice = strings.TrimSpace(choice)

	if choice == "" {
		return "default"
	}

	if idx, err := strconv.Atoi(choice); err == nil && idx >= 1 && idx <= len(flavors) {
		return flavors[idx-1]
	}

	for _, f := range flavors {
		if strings.EqualFold(choice, f) {
			return f
		}
	}

	return "default"
}

func AskFlavors() (ok bool, devUrl, stagingUrl, prodUrl string) {
	fmt.Println()
	fmt.Print("  " + style.Question("Configure Flavors (Development/Staging/Production)?") + " " + style.D("[Y/n]: ") + " ")
	input := ReadLine()
	input = strings.TrimSpace(input)
	if input != "" && strings.ToLower(input[:1]) == "n" {
		return false, "", "", ""
	}

	fmt.Println()
	fmt.Print("  " + style.Question("Dev API base URL") + " " + style.D("(default: http://localhost:3000): ") + " ")
	devUrl = ReadLine()
	if devUrl == "" {
		devUrl = "http://localhost:3000"
	}

	fmt.Print("  " + style.Question("Staging API base URL") + " " + style.D("(default: https://staging.example.com): ") + " ")
	stagingUrl = ReadLine()
	if stagingUrl == "" {
		stagingUrl = "https://staging.example.com"
	}

	fmt.Print("  " + style.Question("Production API base URL") + " " + style.D("(default: https://api.example.com): ") + " ")
	prodUrl = ReadLine()
	if prodUrl == "" {
		prodUrl = "https://api.example.com"
	}

	return true, devUrl, stagingUrl, prodUrl
}

func AskYesNo(prompt string) bool {
	fmt.Println()
	fmt.Print("  " + style.Question(prompt) + " " + style.D("[Y/n]: ") + " ")
	input := ReadLine()
	input = strings.TrimSpace(input)
	if input == "" {
		return true
	}
	first := strings.ToLower(string(input[0]))
	return first == "y"
}

func AskSmartFeatures() (responsiveLayout bool, locales []string) {
	fmt.Println()
	fmt.Println("  " + style.Question("Configure Smart Features"))
	fmt.Println("  " + menuItemStyled("1", "Responsive Layout (Mobile + Tablet/Web)"))
	fmt.Println("  " + menuItemStyled("2", "Localization (Multi-language L10n)"))
	fmt.Println("  " + menuItemStyled("3", "Both"))
	fmt.Println("  " + menuItemStyled("4", "None"))
	fmt.Print("  " + style.D("Choice (1-4, default: 4): ") + " ")

	choice := ReadLine()
	if choice == "" {
		choice = "4"
	}

	enableL10n := false
	switch strings.TrimSpace(choice) {
	case "1":
		return true, nil
	case "2":
		enableL10n = true
	case "3":
		responsiveLayout = true
		enableL10n = true
	default:
		return false, nil
	}

	if enableL10n {
		fmt.Println()
		fmt.Print("  " + style.Question("Enter locale codes") + " " + style.D("(comma-separated, e.g. en,ar,fr): ") + " ")
		input := ReadLine()
		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Println("  " + style.Warn("No locales entered. Using defaults: en,ar"))
			return responsiveLayout, []string{"en", "ar"}
		}
		for _, part := range strings.Split(input, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				locales = append(locales, part)
			}
		}
		if len(locales) == 0 {
			fmt.Println("  " + style.Warn("No valid locales. Using defaults: en,ar"))
			return responsiveLayout, []string{"en", "ar"}
		}
		fmt.Println("  " + style.Ok("Languages: "+strings.Join(locales, ", ")))
	}

	return responsiveLayout, locales
}

func menuItemStyled(num, label string) string {
	return style.S(num+".", style.Dim) + "  " + label
}
