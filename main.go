package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"flutter_scaffolder/internal/generator"
	"flutter_scaffolder/internal/prompts"
	"flutter_scaffolder/internal/runner"
	"flutter_scaffolder/internal/style"
)

func askFeatureName() string {
	fmt.Print("  " + style.D("Enter feature name") + " " + style.D("(snake_case, e.g. profile_settings): "))
	return prompts.ReadLine()
}

func runFlutter(projectPath, flavor string) {
	if flavor == "" || flavor == "default" {
		fmt.Println("\n  " + style.Info("Running: ") + style.B("flutter run"))
		if err := runner.ExecuteInDir(projectPath, "flutter", "run"); err != nil {
			fmt.Println("\n  " + style.Fail(fmt.Sprintf("flutter run exited: %v", err)))
		}
		return
	}
	entry := fmt.Sprintf("lib/main_%s.dart", flavor)
	fmt.Println("\n  " + style.Info("Running: ") + style.B(fmt.Sprintf("flutter run --dart-define=FLAVOR=%s -t %s", flavor, entry)))
	if err := runner.ExecuteInDir(projectPath, "flutter", "run", "--dart-define", fmt.Sprintf("FLAVOR=%s", flavor), "-t", entry); err != nil {
		fmt.Println("\n  " + style.Fail(fmt.Sprintf("flutter run exited: %v", err)))
	}
}

func projectLoop(projectPath string) {
	for {
		switch prompts.AskMainAction() {
		case prompts.ActionRun:
			flavors := generator.DetectFlavors(projectPath)
			flavor := "default"
			if len(flavors) > 0 {
				flavor = prompts.AskFlavorSelection(flavors)
			}
			runFlutter(projectPath, flavor)
		case prompts.ActionFeature:
			fmt.Println()
			style.SubHeader("New Feature")
			name := askFeatureName()
			name = strings.TrimSpace(name)
			if name == "" {
				fmt.Println("  " + style.Warn("Feature name cannot be empty, skipping."))
				continue
			}
			fmt.Println("\n  " + style.Info(fmt.Sprintf("Creating feature '%s'...", name)))
			if err := generator.CreateFeature(projectPath, name); err != nil {
				fmt.Println("\n  " + style.Fail(fmt.Sprintf("Failed to create feature: %v", err)))
				return
			}
		case prompts.ActionBrowse:
			browseProject(projectPath)
		case prompts.ActionComponent:
			applyComponent(projectPath)
		case prompts.ActionExit:
			return
		}
	}
}

type compApply struct {
	Apply func() error
	Deps  []string
}

func applyComponent(projectPath string) {
	comp := prompts.AskEnterpriseComponent()

	fmt.Println()
	var features []compApply
	switch comp {
	case prompts.CompErrorHandling:
		features = []compApply{{Apply: func() error { return generator.ApplyErrorHandling(projectPath) }, Deps: nil}}
	case prompts.CompDarkMode:
		features = []compApply{{Apply: func() error { return generator.ApplyDarkMode(projectPath) }, Deps: nil}}
	case prompts.CompPermissions:
		features = []compApply{{Apply: func() error { return generator.ApplyPermissionsFramework(projectPath) }, Deps: []string{"permission_handler"}}}
	case prompts.CompSecretStorage:
		features = []compApply{{Apply: func() error { return generator.ApplySecretStorage(projectPath) }, Deps: []string{"flutter_secure_storage"}}}
	case prompts.CompPlatformSvc:
		features = []compApply{{Apply: func() error { return generator.ApplyPlatformService(projectPath) }, Deps: []string{"open_filex"}}}
	case prompts.CompImageCache:
		features = []compApply{{Apply: func() error { return generator.ApplyImageCacheService(projectPath) }, Deps: []string{"cached_network_image", "flutter_cache_manager"}}}
	case prompts.CompAppUpdate:
		features = []compApply{{Apply: func() error { return generator.ApplyAppUpdateService(projectPath) }, Deps: []string{"package_info_plus", "url_launcher"}}}
	case prompts.CompShare:
		features = []compApply{{Apply: func() error { return generator.ApplyShareService(projectPath) }, Deps: []string{"share_plus"}}}
	case prompts.CompConnectivity:
		features = []compApply{{Apply: func() error { return generator.ApplyConnectivityService(projectPath) }, Deps: []string{"connectivity_plus"}}}
	case prompts.CompBiometric:
		features = []compApply{{Apply: func() error { return generator.ApplyBiometricAuthService(projectPath) }, Deps: []string{"local_auth"}}}
	case prompts.CompInAppReview:
		features = []compApply{{Apply: func() error { return generator.ApplyInAppReviewService(projectPath) }, Deps: []string{"in_app_review"}}}
	case prompts.CompNotifications:
		features = []compApply{{Apply: func() error { return generator.ApplyNotificationService(projectPath) }, Deps: []string{"flutter_local_notifications"}}}
	case prompts.CompFilePicker:
		features = []compApply{{Apply: func() error { return generator.ApplyFilePickerService(projectPath) }, Deps: []string{"file_picker"}}}
	case prompts.CompApiCache:
		features = []compApply{{Apply: func() error { return generator.ApplyApiCacheService(projectPath) }, Deps: nil}}
	case prompts.CompDeepLink:
		features = []compApply{{Apply: func() error { return generator.ApplyDeepLinkService(projectPath) }, Deps: []string{"app_links"}}}
	case prompts.CompAuth:
		features = []compApply{{Apply: func() error { return generator.ApplyAuthService(projectPath) }, Deps: nil}}
	case prompts.CompNetworkLogger:
		features = []compApply{{Apply: func() error { return generator.ApplyNetworkLoggerInterceptor(projectPath) }, Deps: nil}}
	case prompts.CompHaptic:
		features = []compApply{{Apply: func() error { return generator.ApplyHapticService(projectPath) }, Deps: nil}}
	case prompts.CompPaginatedList:
		features = []compApply{{Apply: func() error { return generator.ApplyPaginatedList(projectPath) }, Deps: nil}}
	case prompts.CompRefreshable:
		features = []compApply{{Apply: func() error { return generator.ApplyRefreshableWidget(projectPath) }, Deps: nil}}
	case prompts.CompStateWidgets:
		features = []compApply{{Apply: func() error { return generator.ApplyStateWidgets(projectPath) }, Deps: nil}}
	case prompts.CompDebouncer:
		features = []compApply{{Apply: func() error { return generator.ApplyDebouncer(projectPath) }, Deps: nil}}
	case prompts.CompFormValidator:
		features = []compApply{{Apply: func() error { return generator.ApplyFormValidator(projectPath) }, Deps: nil}}
	case prompts.CompSplashScreen:
		features = []compApply{{Apply: func() error { return generator.ApplySplashScreen(projectPath) }, Deps: nil}}
	case prompts.CompLocalization:
		fmt.Println()
		fmt.Print("  " + style.Question("Enter locale codes") + " " + style.D("(comma-separated, e.g. en,ar,fr,de,tr): ") + " ")
		input := prompts.ReadLine()
		input = strings.TrimSpace(input)
		locales := []string{"en", "ar"}
		if input != "" {
			var parts []string
			for _, p := range strings.Split(input, ",") {
				p = strings.TrimSpace(p)
				if p != "" {
					parts = append(parts, p)
				}
			}
			if len(parts) > 0 {
				locales = parts
			}
		}
		fmt.Println("  " + style.Ok("Languages: "+strings.Join(locales, ", ")))
		features = []compApply{{
			Apply: func() error {
				if err := generator.ApplySmartFeatures(projectPath, false, locales); err != nil {
					return err
				}
				if err := runner.ExecuteInDir(projectPath, "flutter", "pub", "get"); err != nil {
					return fmt.Errorf("flutter pub get failed: %w", err)
				}
				if err := runner.ExecuteInDir(projectPath, "flutter", "gen-l10n"); err != nil {
					return fmt.Errorf("flutter gen-l10n failed: %w", err)
				}
				return nil
			},
			Deps: nil,
		}}
	case prompts.CompResponsiveLayout:
		features = []compApply{{
			Apply: func() error { return generator.ApplySmartFeatures(projectPath, true, nil) },
			Deps:  nil,
		}}
	default:
		return
	}

	for _, f := range features {
		if err := f.Apply(); err != nil {
			fmt.Println("\n  " + style.Fail(fmt.Sprintf("%v", err)))
			return
		}
		if len(f.Deps) > 0 {
			fmt.Println("  " + style.Info("Installing: "+strings.Join(f.Deps, ", ")))
			args := append([]string{"pub", "add"}, f.Deps...)
			if err := runner.ExecuteInDir(projectPath, "dart", args...); err != nil {
				fmt.Println("\n  " + style.Fail(fmt.Sprintf("Failed to install deps: %v", err)))
			}
		}
	}
	fmt.Println("\n  " + style.Ok("Component applied successfully!"))
}

func isFlutterProject(path string) bool {
	info, err := os.Stat(filepath.Join(path, "pubspec.yaml"))
	if err != nil || info.IsDir() {
		return false
	}
	libDir, err := os.Stat(filepath.Join(path, "lib"))
	return err == nil && libDir.IsDir()
}

func main() {
	fmt.Println()
	fmt.Println("  " + style.C(style.Bold+"╔═══════════════════════════════════════════════╗"))
	fmt.Println("  " + style.C(style.Bold+"║       Flutter Project Scaffolder              ║"))
	fmt.Println("  " + style.C(style.Bold+"╚═══════════════════════════════════════════════╝"))
	fmt.Println()

	target := "."
	if len(os.Args) > 1 {
		target = os.Args[1]
	}

	if isFlutterProject(target) {
		fmt.Println("  " + style.B("Project: ") + style.C(target))
		fmt.Println()
		projectLoop(target)
		fmt.Println()
		fmt.Println("  " + style.C(style.Bold+"╔═══════════════════════════════════════════════╗"))
		fmt.Println("  " + style.C(style.Bold+"║  See you next time!                          ║"))
		fmt.Printf("  "+style.C(style.Bold+"║  fs.exe %-36s ║\n"), target)
		fmt.Println("  " + style.C(style.Bold+"╚═══════════════════════════════════════════════╝"))
		fmt.Println()
		return
	}

	style.Header("NEW PROJECT")

	projectName := prompts.AskForProjectName()
	projectType := prompts.AskForProjectType()
	platforms := prompts.AskForPlatforms()

	fmt.Println()
	fmt.Println("  " + style.C(style.Bold+"┌── Config Summary ─────────────────────────┐"))
	fmt.Println("  " + style.C("│") + "  " + style.D("Name:") + "      " + style.B(projectName) + "          " + style.C("│"))
	fmt.Println("  " + style.C("│") + "  " + style.D("Type:") + "      " + style.B(projectType) + "          " + style.C("│"))
	fmt.Println("  " + style.C("│") + "  " + style.D("Platforms:") + " " + style.B(platforms) + "  " + style.C("│"))
	fmt.Println("  " + style.C(style.Bold+"└──────────────────────────────────────────────┘"))
	fmt.Println()

	style.Progress(1, 3, "Creating Flutter project...")

	if err := runner.LookPath("flutter"); err != nil {
		fmt.Println("\n  " + style.Fail("Flutter is not installed or not in PATH."))
		fmt.Println("  " + style.D("Install from: https://docs.flutter.dev/get-started/install"))
		return
	}

	createArgs := []string{"create", "--project-name", projectName}
	if projectType != "app" {
		createArgs = append(createArgs, "--template", projectType)
	}
	createArgs = append(createArgs, "--platforms", platforms, projectName)

	if err := runner.Execute("flutter", createArgs...); err != nil {
		fmt.Println("\n  " + style.Fail(fmt.Sprintf("Failed to create Flutter project: %v", err)))
		return
	}

	projectPath := projectName

	style.Progress(2, 3, "Applying enterprise architecture...")
	if err := generator.CreateArchitecture(projectPath, projectName); err != nil {
		fmt.Println("\n  " + style.Fail(fmt.Sprintf("Failed to apply architecture: %v", err)))
		return
	}

	style.Progress(3, 3, "Installing base dependencies...")

	packages := []string{
		"flutter_riverpod",
		"go_router",
		"dio",
		"shared_preferences",
		"path_provider",
		"flutter_awesome_logger",
	}

	pubArgs := append([]string{"pub", "add"}, packages...)

	if err := runner.ExecuteInDir(projectPath, "dart", pubArgs...); err != nil {
		fmt.Println("\n  " + style.Fail(fmt.Sprintf("Failed to install dependencies: %v", err)))
		return
	}

	fmt.Println()
	fmt.Println("  " + style.Ok("Base dependencies installed!"))

	projectLoop(projectPath)

	fmt.Println()
	fmt.Println("  " + style.C(style.Bold+"╔═══════════════════════════════════════════════╗"))
	fmt.Printf("  "+style.C(style.Bold+"║  Project '%s' is ready!                    ║\n"), projectName)
	fmt.Println("  " + style.C(style.Bold+"║                                               ║"))
	fmt.Printf("  "+style.C(style.Bold+"║  cd %-44s ║\n"), projectName)
	fmt.Println("  " + style.C(style.Bold+"║  fs.exe . to run again                      ║"))
	fmt.Println("  " + style.C(style.Bold+"╚═══════════════════════════════════════════════╝"))
	fmt.Println()
}
